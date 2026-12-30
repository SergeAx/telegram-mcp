package tg

import (
	"context"
	"fmt"
	"time"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
	"github.com/pkg/errors"
)

type DraftArguments struct {
	Name    string `json:"name" jsonschema:"required,description=Name of the dialog"`
	Topic   int    `json:"topic,omitzero" jsonschema:"description=ID of a forum topic from tg_topics to draft in"`
	Text    string `json:"text" jsonschema:"required,description=Plain text of the message; empty text with replace clears the draft"`
	Replace bool   `json:"replace,omitzero" jsonschema:"description=Overwrite a different unsent draft; it may be the user's own so ask them first"`
}

type DraftResponse struct {
	Success bool       `json:"success"`
	Reason  string     `json:"reason,omitempty"`
	Draft   *DraftInfo `json:"draft,omitempty"`
}

type DraftInfo struct {
	Text string `json:"text"`
	When string `json:"when"`
}

func (c *Client) SendDraft(args DraftArguments) (*mcp.ToolResponse, error) {
	var rsp DraftResponse
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) (err error) {
		api := client.API()

		inputPeer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		rsp, err = saveDraft(ctx, api, inputPeer, args)

		return err
	}); err != nil {
		return nil, errors.Wrap(err, "failed to send draft")
	}

	return messageResponse(rsp)
}

func saveDraft(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, args DraftArguments) (DraftResponse, error) {
	// This also catches a missing topic: Telegram reports a save there as done.
	existing, err := currentDraft(ctx, api, peer, args.Topic)
	if err != nil {
		return DraftResponse{}, fmt.Errorf("read the current draft: %w", err)
	}
	if existing != nil && !args.Replace {
		switch existing.Text {
		case "":
			return DraftResponse{Reason: "kept the existing draft, which has no text but has media or a reply", Draft: existing}, nil
		case args.Text:
		default:
			return DraftResponse{Reason: "kept the existing draft, which has a different text", Draft: existing}, nil
		}
	}

	ok, err := api.MessagesSaveDraft(ctx, &tg.MessagesSaveDraftRequest{
		Peer:    peer,
		ReplyTo: topicReply(args.Topic),
		Message: args.Text,
	})
	if err != nil {
		return DraftResponse{}, fmt.Errorf("save draft: %w", err)
	}
	if !ok {
		return DraftResponse{Reason: "Telegram did not save the draft"}, nil
	}

	return DraftResponse{Success: true}, nil
}

// currentDraft returns nil when there is no draft.
func currentDraft(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, topic int) (*DraftInfo, error) {
	if topic != 0 {
		found, err := getTopic(ctx, api, peer, topic)
		if err != nil {
			return nil, err
		}

		return draftInfo(found.Draft, topic), nil
	}

	found, err := api.MessagesGetPeerDialogs(ctx, []tg.InputDialogPeerClass{&tg.InputDialogPeer{Peer: peer}})
	if err != nil {
		return nil, fmt.Errorf("get dialog: %w", err)
	}
	for _, item := range found.Dialogs {
		if dialog, ok := item.(*tg.Dialog); ok {
			return draftInfo(dialog.Draft, topic), nil
		}
	}

	return nil, errors.New("the answer has no such dialog")
}

func draftInfo(raw tg.DraftMessageClass, topic int) *DraftInfo {
	draft, ok := raw.(*tg.DraftMessage)
	if !ok {
		return nil
	}

	_, rich := draft.GetRichMessage()
	if draft.Message == "" && !rich && draft.Media == nil && !repliesToMessage(draft.ReplyTo, topic) {
		return nil
	}

	return &DraftInfo{
		Text: messageText(draft),
		When: time.Unix(int64(draft.Date), 0).Format(time.DateTime),
	}
}

// repliesToMessage is false for a reply that only tells the topic of the draft.
func repliesToMessage(reply tg.InputReplyToClass, topic int) bool {
	switch r := reply.(type) {
	case nil, *tg.InputReplyToMonoForum:
		return false
	case *tg.InputReplyToMessage:
		return r.ReplyToMsgID != 0 && r.ReplyToMsgID != topic
	default:
		return true
	}
}

// topicReply sets no message to reply to: Telegram would keep that reply as
// an empty draft after the text is cleared.
func topicReply(topic int) tg.InputReplyToClass {
	if topic == 0 {
		return nil
	}

	return &tg.InputReplyToMessage{TopMsgID: topic}
}
