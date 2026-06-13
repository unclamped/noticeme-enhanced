package noticeme

import (
	"fmt"
	"strings"

	"git.sr.ht/~taiite/senpai/irc"
)

type Message struct {
	Network string
	Channel string // a #channel or a user
	Author  string
	Text    string

	isMe bool
}

func fromIrcMessage(msg irc.Message, sess *irc.Session, netID string) Message {
	user := msg.Prefix.Name
	channel := msg.Params[0]
	txt := msg.Params[1]

	return Message{
		Network: netID,
		Channel: channel,
		Author:  user,
		Text:    txt,
		isMe:    sess.IsMe(user),
	}
}

func (m Message) IsPrivate() bool {
	return m.Channel[0] != '#'
}

func (m Message) IsHighlight(matches []string, privmsg bool) bool {
	if m.IsPrivate() && !m.isMe {
		return privmsg
	}

	lower := make([]string, len(matches))
	for i, h := range matches {
		lower[i] = strings.ToLower(h)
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
	if m.Network != "" {
		return fmt.Sprintf("[%s/%s] <%s> %s", m.Network, c, m.Author, m.Text)
	}
	return fmt.Sprintf("[%s] <%s> %s", c, m.Author, m.Text)
}
