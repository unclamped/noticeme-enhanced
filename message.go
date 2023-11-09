package noticeme

import (
	"fmt"
	"strings"

	"git.sr.ht/~taiite/senpai/irc"
)

type Message struct {
	Channel string // a #channel or a user
	Author  string

	Text string

	isMe bool
}

func fromIrcMessage(msg irc.Message, sess *irc.Session) Message {
	user := msg.Prefix.Name
	channel := msg.Params[0]
	txt := msg.Params[1]

	return Message{
		Channel: channel,
		Author:  user,
		Text:    txt,
		isMe:    sess.IsMe(user),
	}
}

func (m Message) IsPrivate() bool {
	return m.Channel[0] != '#'
}

func (m Message) IsHighlight(matches []string) bool {
	// special case: if the message is a PM and is not
	// sent by us, highlight
	if m.IsPrivate() && !m.isMe {
		return true
	}

	lower := make([]string, len(matches))

	for i, m := range matches {
		lower[i] = strings.ToLower(m)
	}

	for _, l := range lower {
		if strings.Contains(strings.ToLower(m.Text), l) {
			return true
		}
	}

	return false
}
func (m Message) String() string {
	c := m.Channel

	if m.IsPrivate() {
		c = "private"
	}
	return fmt.Sprintf("[%s] <%s> %s", c, m.Author, m.Text)
}
