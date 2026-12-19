package tg

import (
	"slices"
	"testing"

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
