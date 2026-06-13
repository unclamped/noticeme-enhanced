package noticeme

import (
	"fmt"
	"log"
	"net"

	"git.sr.ht/~taiite/senpai/irc"
)

type network struct {
	NetID string

	in      <-chan irc.Message
	out     chan<- irc.Message
	session *irc.Session
}

type Bouncer struct {
	networks []*network

	Server             string
	Username, Password string

	Messages chan Message
}

func NewBouncer(server, username, password string) *Bouncer {
	b := Bouncer{
		Server:   server,
		Username: username,
		Password: password,
	}
	b.Messages = make(chan Message, 100)

	return &b
}

func (b *Bouncer) Connect() error {
	return b.newNetwork("", false)
}

func (b *Bouncer) newNetwork(netID string, background bool) error {
	auth := irc.SASLPlain{
		Username: b.Username,
		Password: b.Password,
	}

	params := irc.SessionParams{
		Nickname: "NoticeMe",
		Username: b.Username,
		RealName: b.Username,
		NetID:    netID,
		Auth:     &auth,
	}

	conn, err := net.Dial("tcp", b.Server)
	if err != nil {
		return fmt.Errorf("net.Dial: %w", err)
	}

	n := &network{
		NetID: netID,
	}

	n.in, n.out = irc.ChanInOut(conn)
	n.session = irc.NewSession(n.out, params)

	b.networks = append(b.networks, n)

	if background {
		go b.monitorNetwork(n)
	} else {
		b.monitorNetwork(n)
	}

	return nil
}

func (b *Bouncer) hasNetID(netID string) bool {
	for _, net := range b.networks {
		if net.NetID == netID {
			return true
		}
	}
	return false
}

func (b *Bouncer) monitorNetwork(n *network) {
	log.Printf("Monitoring NetID<%s>", n.NetID)

	for msg := range n.in {
		switch msg.Command {
		case "PRIVMSG":
			b.Messages <- fromIrcMessage(msg, n.session, n.NetID)
		case "BOUNCER":
			if msg.Params[0] != "NETWORK" {
				log.Printf("[%s] Invalid BOUNCER message, stopping. msg: %+v", n.NetID, msg)
				break
			}

			if !b.hasNetID(msg.Params[1]) {
				b.newNetwork(msg.Params[1], true)
			}
		}
	}
}
