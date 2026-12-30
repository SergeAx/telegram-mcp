package tg

import (
	"context"
	"slices"
	"testing"

	"github.com/gotd/td/bin"
	"github.com/gotd/td/telegram"
	"github.com/gotd/td/tg"
)

func TestMessageTopic(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply tg.MessageReplyHeaderClass
		forum bool
		want  int
	}{
		{"posted in a topic", &tg.MessageReplyHeader{ForumTopic: true, ReplyToMsgID: 42}, true, 42},
		{"reply within a topic", &tg.MessageReplyHeader{ForumTopic: true, ReplyToMsgID: 57, ReplyToTopID: 42}, true, 42},
		{"posted in General", nil, true, generalTopicID},
		{"reply within General", &tg.MessageReplyHeader{ReplyToMsgID: 57}, true, generalTopicID},
		{"reply outside a forum", &tg.MessageReplyHeader{ReplyToMsgID: 57, ReplyToTopID: 42}, false, 0},
		{"plain message outside a forum", nil, false, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := messageTopic(&tg.Message{ReplyTo: tc.reply}, tc.forum); got != tc.want {
				t.Errorf("messageTopic() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestHistoryInfoTopic(t *testing.T) {
	h, err := newHistory(&tg.MessagesChannelMessages{
		Messages: []tg.MessageClass{
			&tg.Message{ID: 1, PeerID: &tg.PeerChannel{ChannelID: 10}},
			&tg.Message{ID: 2, PeerID: &tg.PeerChannel{ChannelID: 20}},
			&tg.Message{ID: 3, PeerID: &tg.PeerUser{UserID: 10}},
		},
		Chats: []tg.ChatClass{
			&tg.Channel{ID: 10, Forum: true},
			&tg.Channel{ID: 20},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	infos := h.Info()
	got := make([]int, 0, len(infos))
	for _, m := range infos {
		got = append(got, m.Topic)
	}
	if want := []int{generalTopicID, 0, 0}; !slices.Equal(got, want) {
		t.Errorf("topics = %v, want %v", got, want)
	}
}

func TestDialogsMarkForums(t *testing.T) {
	d, err := newDialogs(&tg.MessagesDialogs{
		Dialogs: []tg.DialogClass{
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 10}},
			&tg.Dialog{Peer: &tg.PeerChannel{ChannelID: 20}},
			&tg.Dialog{Peer: &tg.PeerUser{UserID: 10}},
		},
		Messages: []tg.MessageClass{
			&tg.Message{
				PeerID:  &tg.PeerChannel{ChannelID: 10},
				ReplyTo: &tg.MessageReplyHeader{ForumTopic: true, ReplyToMsgID: 42},
			},
		},
		Chats: []tg.ChatClass{
			&tg.Channel{ID: 10, Title: "forum", Forum: true},
			&tg.Channel{ID: 20, Title: "channel"},
		},
		Users: []tg.UserClass{&tg.User{ID: 10, FirstName: "user"}},
	}, false)
	if err != nil {
		t.Fatal(err)
	}

	infos := d.Info()
	got := make([]bool, 0, len(infos))
	for _, info := range infos {
		got = append(got, info.Forum)
	}
	if want := []bool{true, false, false}; !slices.Equal(got, want) {
		t.Fatalf("forum marks = %v, want %v", got, want)
	}
	if topic := infos[0].LastMessage.Topic; topic != 42 {
		t.Errorf("last message topic = %d, want 42", topic)
	}
}

func TestTopicsResponse(t *testing.T) {
	page := func(count int, byCreateDate bool) *tg.MessagesForumTopics {
		return &tg.MessagesForumTopics{
			Count:             count,
			OrderByCreateDate: byCreateDate,
			Topics: []tg.ForumTopicClass{
				&tg.ForumTopic{ID: 1, Title: "General", TopMessage: 90, Date: 100, UnreadCount: 3},
				&tg.ForumTopic{ID: 42, Title: "News", TopMessage: 80, Date: 200},
				&tg.ForumTopicDeleted{ID: 43},
			},
			Messages: []tg.MessageClass{
				&tg.Message{ID: 90, Date: 1900},
				&tg.MessageService{ID: 80, Date: 1800},
			},
		}
	}
	later := topicsOffset{Date: 2000, MsgID: 95, Topic: 7}

	for _, tc := range []struct {
		name   string
		raw    *tg.MessagesForumTopics
		offset topicsOffset
		want   string
	}{
		{"whole list on the first page", page(3, false), topicsOffset{}, ""},
		{"more topics than the first page", page(9, false), topicsOffset{}, "1800:80:42"},
		{"ordered by creation date", page(9, true), topicsOffset{}, "200:80:42"},
		{"later page", page(9, false), later, "1800:80:42"},
		{"empty last page", &tg.MessagesForumTopics{Count: 9}, later, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := topicsResponse(tc.raw, tc.offset).Offset; got != tc.want {
				t.Errorf("offset = %q, want %q", got, tc.want)
			}
		})
	}

	got := topicsResponse(page(3, false), topicsOffset{}).Topics
	want := []TopicInfo{{ID: 1, Title: "General", UnreadCount: 3}, {ID: 42, Title: "News"}}
	if !slices.Equal(got, want) {
		t.Errorf("topics = %+v, want %+v", got, want)
	}
}

func TestTopicsResponsePinned(t *testing.T) {
	raw := &tg.MessagesForumTopics{
		Count: 9,
		Topics: []tg.ForumTopicClass{
			&tg.ForumTopic{ID: 42, TopMessage: 80},
			&tg.ForumTopic{ID: 7, TopMessage: 70, Pinned: true},
		},
		Messages: []tg.MessageClass{&tg.Message{ID: 80, Date: 1800}, &tg.Message{ID: 70, Date: 1700}},
	}

	for _, tc := range []struct {
		name   string
		offset topicsOffset
		want   []TopicInfo
	}{
		{"kept on the first page", topicsOffset{}, []TopicInfo{{ID: 42}, {ID: 7}}},
		{"dropped from later pages", topicsOffset{Date: 2000, MsgID: 95, Topic: 5}, []TopicInfo{{ID: 42}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rsp := topicsResponse(raw, tc.offset)
			if !slices.Equal(rsp.Topics, tc.want) {
				t.Errorf("topics = %+v, want %+v", rsp.Topics, tc.want)
			}
			if want := "1700:70:7"; rsp.Offset != want {
				t.Errorf("offset = %q, want %q", rsp.Offset, want)
			}
		})
	}
}

func TestTopicsOffsetRoundTrip(t *testing.T) {
	for _, o := range []topicsOffset{{}, {Date: 1731700000, MsgID: 607738, Topic: 42}} {
		got, err := parseTopicsOffset(o.String())
		if err != nil {
			t.Fatalf("parseTopicsOffset(%q): %v", o.String(), err)
		}
		if got != o {
			t.Errorf("round trip: got %+v, want %+v", got, o)
		}
	}
}

func TestParseTopicsOffsetInvalid(t *testing.T) {
	for _, s := range []string{"1:2", "1:2:x", "end"} {
		if _, err := parseTopicsOffset(s); err == nil {
			t.Errorf("parseTopicsOffset(%q) succeeded, want an error", s)
		}
	}
}

func TestGetTopic(t *testing.T) {
	api := tg.NewClient(telegram.InvokeFunc(func(_ context.Context, _ bin.Encoder, output bin.Decoder) error {
		output.(*tg.MessagesForumTopics).Topics = []tg.ForumTopicClass{&tg.ForumTopic{ID: 42}, &tg.ForumTopicDeleted{ID: 43}}

		return nil
	}))

	for id, want := range map[int]bool{42: true, 43: false, 44: false} {
		topic, err := getTopic(t.Context(), api, &tg.InputPeerChannel{}, id)
		if got := err == nil && topic.ID == id; got != want {
			t.Errorf("getTopic(%d) found = %t, want %t", id, got, want)
		}
	}
}

func TestTopicReply(t *testing.T) {
	if got := topicReply(0); got != nil {
		t.Errorf("topicReply(0) = %v, want nil", got)
	}

	reply, ok := topicReply(42).(*tg.InputReplyToMessage)
	if !ok || reply.TopMsgID != 42 || reply.ReplyToMsgID != 0 {
		t.Errorf("topicReply(42) = %v, want only the topic set", reply)
	}
}

func TestSearchTopicNeedsName(t *testing.T) {
	if _, err := (&Client{}).Search(SearchArguments{Query: "q", Topic: 42}); err == nil {
		t.Error("Search with a topic but no name succeeded, want an error")
	}
}
