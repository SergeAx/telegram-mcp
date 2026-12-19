package tg

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/gotd/td/tg"
	mcp "github.com/metoro-io/mcp-golang"
)

type TopicsArguments struct {
	Name   string `json:"name" jsonschema:"required,description=Name of the forum dialog"`
	Offset string `json:"offset,omitempty" jsonschema:"description=Offset for continuation"`
}

type TopicInfo struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	UnreadCount int    `json:"unread_count,omitzero"`
}

type TopicsResponse struct {
	Topics []TopicInfo `json:"topics"`
	Offset string      `json:"offset,omitempty"`
}

const (
	topicsPageSize = 100
	generalTopicID = 1
)

// GetTopics returns a list of topics in a forum dialog
func (c *Client) GetTopics(args TopicsArguments) (*mcp.ToolResponse, error) {
	offset, err := parseTopicsOffset(args.Offset)
	if err != nil {
		return nil, fmt.Errorf("parse offset: %w", err)
	}

	var raw *tg.MessagesForumTopics
	client := c.T()
	if err := client.Run(context.Background(), func(ctx context.Context) error {
		api := client.API()

		peer, err := getInputPeerFromName(ctx, api, args.Name)
		if err != nil {
			return fmt.Errorf("get inputPeer from name: %w", err)
		}

		raw, err = api.MessagesGetForumTopics(ctx, &tg.MessagesGetForumTopicsRequest{
			Peer:        peer,
			OffsetDate:  offset.Date,
			OffsetID:    offset.MsgID,
			OffsetTopic: offset.Topic,
			Limit:       topicsPageSize,
		})
		if err != nil {
			return fmt.Errorf("get forum topics: %w", err)
		}

		return nil
	}); err != nil {
		return nil, fmt.Errorf("get topics: %w", err)
	}

	jsonData, err := json.Marshal(topicsResponse(raw, offset))
	if err != nil {
		return nil, fmt.Errorf("marshal response: %w", err)
	}

	return mcp.NewToolResponse(mcp.NewTextContent(string(jsonData))), nil
}

func topicsResponse(raw *tg.MessagesForumTopics, offset topicsOffset) TopicsResponse {
	dates := make(map[int]int, len(raw.Messages))
	for _, msg := range raw.Messages {
		if m, ok := msg.AsNotEmpty(); ok {
			dates[m.GetID()] = m.GetDate()
		}
	}

	rsp := TopicsResponse{Topics: make([]TopicInfo, 0, len(raw.Topics))}
	next := offset
	for _, item := range raw.Topics {
		topic, ok := item.(*tg.ForumTopic)
		if !ok {
			continue
		}

		date := dates[topic.TopMessage]
		if raw.OrderByCreateDate {
			date = topic.Date
		}
		next = topicsOffset{Date: cmp.Or(date, next.Date), MsgID: topic.TopMessage, Topic: topic.ID}

		// The first page starts with all pinned topics, later ones repeat them.
		if topic.Pinned && offset != (topicsOffset{}) {
			continue
		}

		rsp.Topics = append(rsp.Topics, TopicInfo{
			ID:          topic.ID,
			Title:       topic.Title,
			UnreadCount: topic.UnreadCount,
		})
	}

	complete := offset == topicsOffset{} && len(raw.Topics) >= raw.Count
	if next != offset && !complete {
		rsp.Offset = next.String()
	}

	return rsp
}

type topicsOffset struct {
	Date  int
	MsgID int
	Topic int
}

func (o topicsOffset) String() string {
	return fmt.Sprintf("%d:%d:%d", o.Date, o.MsgID, o.Topic)
}

func parseTopicsOffset(s string) (topicsOffset, error) {
	if s == "" {
		return topicsOffset{}, nil
	}

	parts := strings.Split(s, ":")
	if len(parts) != 3 {
		return topicsOffset{}, fmt.Errorf("want 3 colon-separated fields, got %q", s)
	}

	var nums [3]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil {
			return topicsOffset{}, fmt.Errorf("invalid number %q: %w", p, err)
		}
		nums[i] = n
	}

	return topicsOffset{Date: nums[0], MsgID: nums[1], Topic: nums[2]}, nil
}

// requireTopic is for calls that Telegram reports as done even when the topic
// does not exist.
func requireTopic(ctx context.Context, api *tg.Client, peer tg.InputPeerClass, id int) error {
	found, err := api.MessagesGetForumTopicsByID(ctx, &tg.MessagesGetForumTopicsByIDRequest{
		Peer:   peer,
		Topics: []int{id},
	})
	if err != nil {
		return fmt.Errorf("get topic %d: %w", id, err)
	}
	if !hasTopic(found.Topics, id) {
		return fmt.Errorf("topic %d not found in this dialog", id)
	}

	return nil
}

func hasTopic(topics []tg.ForumTopicClass, id int) bool {
	return slices.ContainsFunc(topics, func(item tg.ForumTopicClass) bool {
		topic, ok := item.(*tg.ForumTopic)

		return ok && topic.ID == id
	})
}

func isForum(entity any) bool {
	channel, ok := entity.(*tg.Channel)

	return ok && channel.Forum
}

// messageTopic tells General by elimination: its messages carry no topic.
func messageTopic(m *tg.Message, forum bool) int {
	if reply, ok := m.ReplyTo.(*tg.MessageReplyHeader); ok && reply.ForumTopic {
		return cmp.Or(reply.ReplyToTopID, reply.ReplyToMsgID)
	}
	if forum {
		return generalTopicID
	}

	return 0
}
