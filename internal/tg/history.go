package tg

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/gotd/td/telegram/message"
	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
	"github.com/pkg/errors"
)

type HistoryArguments struct {
	Name          string `json:"name" jsonschema:"required,description=Name of the dialog"`
	Topic         int    `json:"topic,omitzero" jsonschema:"description=ID of a forum topic from tg_topics; all topics when empty"`
	Offset        int    `json:"offset,omitempty" jsonschema:"description=Offset for continuation"`
	DocumentsOnly bool   `json:"documents_only,omitzero" jsonschema:"description=Return only messages with a file attached"`
}

const (
	documentsPageSize = 100
	repliesPageSize   = 100
)

type HistoryResponse struct {
	Messages     []MessageInfo `json:"messages"`
	Offset       int           `json:"offset,omitempty"`
	Draft        *DraftInfo    `json:"draft,omitempty"`
	DraftUnknown string        `json:"draft_unknown,omitempty"`
}

func (c *Client) GetHistory(args HistoryArguments) (*mcp.ToolResponse, error) {
	var messagesClass tg.MessagesMessagesClass
	var rsp HistoryResponse
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) (err error) {
		api := client.API()

		inputPeer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		switch {
		case args.DocumentsOnly:
			messagesClass, err = api.MessagesSearch(ctx, &tg.MessagesSearchRequest{
				Peer:     inputPeer,
				TopMsgID: args.Topic,
				Filter:   &tg.InputMessagesFilterDocument{},
				OffsetID: args.Offset,
				Limit:    documentsPageSize,
			})
		case args.Topic != 0:
			messagesClass, err = api.MessagesGetReplies(ctx, &tg.MessagesGetRepliesRequest{
				Peer:     inputPeer,
				MsgID:    args.Topic,
				OffsetID: args.Offset,
				Limit:    repliesPageSize,
			})
		default:
			messagesClass, err = api.MessagesGetHistory(ctx, &tg.MessagesGetHistoryRequest{
				Peer:     inputPeer,
				OffsetID: args.Offset,
			})
		}
		if err != nil {
			return fmt.Errorf("failed to get history: %w", err)
		}
		rsp.addDraft(ctx, api, inputPeer, args)

		return nil
	}); err != nil {
		return nil, errors.Wrap(err, "failed to get history")
	}

	h, err := newHistory(messagesClass)
	if err != nil {
		return nil, errors.Wrap(err, "failed to process history")
	}

	rsp.Messages, rsp.Offset = h.Info(), h.Offset()

	return messageResponse(rsp)
}

func (r *HistoryResponse) addDraft(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, args HistoryArguments) {
	if args.Offset != 0 {
		return
	}

	draft, err := currentDraft(ctx, api, peer, args.Topic)
	if err != nil {
		r.DraftUnknown = fmt.Sprintf("the draft could not be read: %v", err)

		return
	}
	r.Draft = draft
}

func getInputPeerFromName(ctx context.Context, api *tg.Client, name string) (tg.InputPeerClass, error) {
	isCustom := strings.Contains(name, "[") && strings.Contains(name, "]")

	switch {
	case strings.HasPrefix(name, "chn") && isCustom:
		var channelPeer tg.InputPeerChannel
		_, err := fmt.Sscanf(name, "chn[%d:%d]", &channelPeer.ChannelID, &channelPeer.AccessHash)
		if err != nil {
			return nil, errors.Wrapf(err, "scan channel peer(%q)", name)
		}

		return &channelPeer, nil
	case strings.HasPrefix(name, "cht") && isCustom:
		var chatPeer tg.InputPeerChat
		_, err := fmt.Sscanf(name, "cht[%d]", &chatPeer.ChatID)
		if err != nil {
			return nil, errors.Wrapf(err, "scan chat peer(%q)", name)
		}

		return &chatPeer, nil
	default:
		sender := message.NewSender(api)
		inputPeer, err := sender.Resolve(name).AsInputPeer(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to resolve name: %w", err)
		}

		return inputPeer, nil
	}
}

type history struct {
	tg.MessagesMessages
	users map[int64]*tg.User
	chats map[int64]any
}

func newHistory(raw tg.MessagesMessagesClass) (*history, error) {
	var h history
	switch m := raw.(type) {
	case *tg.MessagesMessages:
		h = history{MessagesMessages: *m}
	case *tg.MessagesMessagesSlice:
		h = history{MessagesMessages: tg.MessagesMessages{
			Messages: m.Messages,
			Users:    m.Users,
			Chats:    m.Chats,
		}}
	case *tg.MessagesChannelMessages:
		h = history{MessagesMessages: tg.MessagesMessages{
			Messages: m.Messages,
			Users:    m.Users,
			Chats:    m.Chats,
		}}
	default:
		return nil, fmt.Errorf("unexpected type: %T", raw)
	}

	h.users = make(map[int64]*tg.User)
	for _, u := range h.Users {
		if user, ok := u.(*tg.User); ok {
			h.users[user.ID] = user
		}
	}

	h.chats = make(map[int64]any)
	for _, c := range h.Chats {
		switch v := c.(type) {
		case *tg.Chat:
			h.chats[v.ID] = v
		case *tg.Channel:
			h.chats[v.ID] = v
		}
	}

	return &h, nil
}

func (h *history) peerEntity(p tg.PeerClass) any {
	if u, ok := p.(*tg.PeerUser); ok {
		if user, ok := h.users[u.UserID]; ok {
			return user
		}

		return nil
	}

	return h.chats[getPeerID(p)]
}

func (h *history) Info() []MessageInfo {
	messages := make([]MessageInfo, 0, len(h.Messages))

	for _, msg := range h.Messages {
		if m, ok := msg.(*tg.Message); ok {
			messages = append(messages, h.info(m))
		}
	}

	return messages
}

func (h *history) info(m *tg.Message) MessageInfo {
	var who string
	if from, ok := m.FromID.(*tg.PeerUser); ok {
		if user, ok := h.users[from.UserID]; ok {
			who = getUsername(user)
		}
	}

	return MessageInfo{
		ID:        m.ID,
		Who:       who,
		When:      time.Unix(int64(m.Date), 0).Format(time.DateTime),
		Topic:     messageTopic(m, isForum(h.peerEntity(m.PeerID))),
		Text:      messageText(m),
		Truncated: m.RichMessage.Part,
		Media:     describeMedia(m.Media),
		ts:        m.Date,
	}
}

func (h *history) Offset() int {
	for i := len(h.Messages) - 1; i >= 0; i-- {
		if msg, ok := h.Messages[i].(*tg.Message); ok {
			return msg.ID
		}
	}

	return 0
}
