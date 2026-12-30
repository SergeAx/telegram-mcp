package tg

import (
	"context"
	"fmt"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
)

type MessageArguments struct {
	Name      string `json:"name" jsonschema:"required,description=Name of the dialog"`
	MessageID int    `json:"message_id" jsonschema:"required,description=ID of the message as tg_dialog reports it"`
}

func (c *Client) GetMessage(args MessageArguments) (*mcp.ToolResponse, error) {
	var info MessageInfo
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) error {
		api := client.API()

		peer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		h, msg, err := getMessage(ctx, api, peer, args.MessageID)
		if err != nil {
			return err
		}

		if msg.RichMessage.Part {
			raw, err := api.MessagesGetRichMessage(ctx, &tg.MessagesGetRichMessageRequest{Peer: peer, ID: args.MessageID})
			if err != nil {
				return fmt.Errorf("get full message %d: %w", args.MessageID, err)
			}
			if h, msg, err = findMessage(raw, peer, args.MessageID); err != nil {
				return err
			}
		}
		info = h.info(msg)

		return nil
	}); err != nil {
		return nil, fmt.Errorf("get message: %w", err)
	}

	return messageResponse(info)
}
