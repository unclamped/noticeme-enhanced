package noticeme

import (
	"fmt"
	"strings"

	"git.sr.ht/~taiite/senpai/irc"
)

type Message struct {
	Network string
	Channel string // the buffer: a #channel, or the other party's nick for private messages
	Author  string
	Text    string

	isMe    bool
	private bool
}

func fromIrcMessage(msg irc.Message, nick string, netID string) Message {
	author := msg.Prefix.Name
	target := msg.Params[0]
	isMe := strings.EqualFold(author, nick)
	private := target == "" || !strings.ContainsRune("#&", rune(target[0]))

	channel := target
	if private && !isMe {
		// Incoming private message: target is our own nick, the buffer is
		// named after the sender.
		channel = author
	}

	return Message{
		Network: netID,
		Channel: channel,
		Author:  author,
		Text:    msg.Params[1],
		isMe:    isMe,
		private: private,
	}
}

func (m Message) IsPrivate() bool {
	return m.private
}

func (m Message) IsHighlight(matches []string, privmsg bool) bool {
	// Never notify about our own messages (echoed by the bouncer from other
	// clients).
	if m.isMe {
		return false
	}
	if m.IsPrivate() {
		return privmsg
	}

	text := strings.ToLower(m.Text)
	for _, h := range matches {
		if h != "" && strings.Contains(text, strings.ToLower(h)) {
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
