package tg

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
)

type TranscribeArguments struct {
	Name      string `json:"name" jsonschema:"required,description=Name of the dialog"`
	MessageID int    `json:"message_id" jsonschema:"required,description=ID of a message with media type voice or round_video in tg_dialog"`
}

type TranscribeResponse struct {
	Text    string     `json:"text"`
	Pending bool       `json:"pending,omitzero"`
	Trial   *TrialInfo `json:"trial,omitempty"`
}

type TrialInfo struct {
	Remaining int    `json:"remaining"`
	ResetsAt  string `json:"resets_at,omitempty"`
}

// transcriptionWait leaves room for connecting within the 60 seconds that MCP
// clients commonly give a tool call.
const transcriptionWait = 40 * time.Second

func (c *Client) Transcribe(args TranscribeArguments) (*mcp.ToolResponse, error) {
	updates := make(chan *tg.UpdateTranscribedAudio)
	dispatcher := tg.NewUpdateDispatcher()
	dispatcher.OnTranscribedAudio(func(ctx context.Context, _ tg.Entities, u *tg.UpdateTranscribedAudio) error {
		select {
		case updates <- u:
		case <-ctx.Done():
		}

		return nil
	})

	var result *tg.MessagesTranscribedAudio
	client := c.newClient(dispatcher)
	if err := client.Run(context.Background(), func(ctx context.Context) error {
		api := client.API()

		peer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		_, msg, err := getMessage(ctx, api, peer, args.MessageID)
		if err != nil {
			return err
		}
		if !hasSpeech(msg.Media) {
			return fmt.Errorf("message %d is not a voice or round video message", args.MessageID)
		}

		result, err = api.MessagesTranscribeAudio(ctx, &tg.MessagesTranscribeAudioRequest{Peer: peer, MsgID: args.MessageID})
		if err != nil {
			return fmt.Errorf("transcribe message %d: %w", args.MessageID, err)
		}

		waitCtx, cancel := context.WithTimeout(ctx, transcriptionWait)
		defer cancel()
		followTranscription(waitCtx, result, updates)

		return nil
	}); err != nil {
		return nil, fmt.Errorf("transcribe: %w", err)
	}

	jsonData, err := json.Marshal(transcribeResponse(result))
	if err != nil {
		return nil, fmt.Errorf("marshal response: %w", err)
	}

	return mcp.NewToolResponse(mcp.NewTextContent(string(jsonData))), nil
}

// followTranscription leaves the result pending when ctx ends first.
func followTranscription(ctx context.Context, result *tg.MessagesTranscribedAudio, updates <-chan *tg.UpdateTranscribedAudio) {
	for result.Pending {
		select {
		case u := <-updates:
			if u.TranscriptionID == result.TranscriptionID {
				result.Text, result.Pending = u.Text, u.Pending
			}
		case <-ctx.Done():
			return
		}
	}
}

func transcribeResponse(result *tg.MessagesTranscribedAudio) TranscribeResponse {
	rsp := TranscribeResponse{Text: result.Text, Pending: result.Pending}
	if remaining, ok := result.GetTrialRemainsNum(); ok {
		rsp.Trial = &TrialInfo{Remaining: remaining}
		if until, ok := result.GetTrialRemainsUntilDate(); ok && until != 0 {
			rsp.Trial.ResetsAt = time.Unix(int64(until), 0).Format(time.DateTime)
		}
	}

	return rsp
}
