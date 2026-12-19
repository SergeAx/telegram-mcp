package tg

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
	"github.com/pkg/errors"
)

type DraftArguments struct {
	Name  string `json:"name" jsonschema:"required,description=Name of the dialog"`
	Topic int    `json:"topic,omitzero" jsonschema:"description=ID of a forum topic from tg_topics to draft in"`
	Text  string `json:"text" jsonschema:"required,description=Plain text of the message"`
}

type DraftResponse struct {
	Success bool `json:"success"`
}

func (c *Client) SendDraft(args DraftArguments) (*mcp.ToolResponse, error) {
	var ok bool
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) (err error) {
		api := client.API()

		inputPeer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		if args.Topic != 0 {
			if err := requireTopic(ctx, api, inputPeer, args.Topic); err != nil {
				return err
			}
		}

		ok, err = api.MessagesSaveDraft(ctx, &tg.MessagesSaveDraftRequest{
			Peer:    inputPeer,
			ReplyTo: topicReply(args.Topic),
			Message: args.Text,
		})
		if err != nil {
			return fmt.Errorf("save draft: %w", err)
		}

		return nil
	}); err != nil {
		return nil, errors.Wrap(err, "failed to send draft")
	}

	jsonData, err := json.Marshal(DraftResponse{Success: ok})
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal response")
	}

	return mcp.NewToolResponse(mcp.NewTextContent(string(jsonData))), nil
}

// topicReply sets no message to reply to: Telegram would keep that reply as
// an empty draft after the text is cleared.
func topicReply(topic int) tg.InputReplyToClass {
	if topic == 0 {
		return nil
	}

	return &tg.InputReplyToMessage{TopMsgID: topic}
}
