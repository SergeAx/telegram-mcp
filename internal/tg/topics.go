package tg

import (
	"cmp"

	"github.com/gotd/td/tg"
)

const generalTopicID = 1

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
