package noticeme

import (
	"fmt"
	"log"
	"net"
	"strings"
	"sync"

	"git.sr.ht/~taiite/senpai/irc"
)

type network struct {
	NetID string

	in      <-chan irc.Message
	out     chan<- irc.Message
	session *irc.Session

	// nick is our current nickname on this network. soju assigns the
	// user's own nick on registration, which differs from the "NoticeMe"
	// nick we register with, so it must be tracked from the server replies.
	nick string
}

type Bouncer struct {
	mu       sync.Mutex
	networks map[string]*network
	deleted  map[string]bool

	Server             string
	Username, Password string

	Messages chan Message

	errs chan error
}

func NewBouncer(server, username, password string) *Bouncer {
	return &Bouncer{
		Server:   server,
		Username: username,
		Password: password,
		Messages: make(chan Message, 100),
		networks: make(map[string]*network),
		deleted:  make(map[string]bool),
		errs:     make(chan error, 1),
	}
}

// Connect connects to the bouncer and to every network it reports. It blocks
// until a connection is lost, and always returns a non-nil error so the caller
// can exit and let the supervisor (e.g. Docker's restart policy) reconnect
// from a clean state.
func (b *Bouncer) Connect() error {
	if err := b.newNetwork(""); err != nil {
		return err
	}
	return <-b.errs
}

func (b *Bouncer) fail(err error) {
	select {
	case b.errs <- err:
	default:
	}
}

func (b *Bouncer) newNetwork(netID string) error {
	b.mu.Lock()
	if _, ok := b.networks[netID]; ok || b.deleted[netID] {
		b.mu.Unlock()
		return nil
	}
	n := &network{NetID: netID}
	b.networks[netID] = n
	b.mu.Unlock()

	conn, err := net.Dial("tcp", b.Server)
	if err != nil {
		b.mu.Lock()
		delete(b.networks, netID)
		b.mu.Unlock()
		return fmt.Errorf("net.Dial: %w", err)
	}

	params := irc.SessionParams{
		Nickname: "NoticeMe",
		Username: b.Username,
		RealName: b.Username,
		NetID:    netID,
		Auth: &irc.SASLPlain{
			Username: b.Username,
			Password: b.Password,
		},
	}

	n.in, n.out = irc.ChanInOut(conn)
	n.nick = params.Nickname
	n.session = irc.NewSession(n.out, params)

	go b.monitorNetwork(n)
	return nil
}

func (b *Bouncer) monitorNetwork(n *network) {
	log.Printf("Monitoring NetID<%s>", n.NetID)

	for msg := range n.in {
		switch msg.Command {
		case "PING":
			n.out <- irc.NewMessage("PONG", msg.Params...)
		case "001": // RPL_WELCOME: first param is our nick
			if len(msg.Params) > 0 {
				n.nick = msg.Params[0]
			}
		case "NICK":
			if len(msg.Params) > 0 && msg.Prefix != nil && strings.EqualFold(msg.Prefix.Name, n.nick) {
				n.nick = msg.Params[0]
			}
		case "ERROR":
			log.Printf("[%s] server error: %v", n.NetID, msg.Params)
		case "PRIVMSG":
			if len(msg.Params) < 2 || msg.Prefix == nil {
				continue
			}
			b.Messages <- fromIrcMessage(msg, n.nick, n.NetID)
		case "BOUNCER":
			if len(msg.Params) < 3 || msg.Params[0] != "NETWORK" {
				continue
			}
			netID, attrs := msg.Params[1], msg.Params[2]
			if attrs == "*" {
				// Network was deleted from the bouncer.
				b.mu.Lock()
				b.deleted[netID] = true
				b.mu.Unlock()
				continue
			}
			if err := b.newNetwork(netID); err != nil {
				b.fail(fmt.Errorf("connecting NetID<%s>: %w", netID, err))
				return
			}
		}
	}

	b.mu.Lock()
	deleted := b.deleted[n.NetID]
	delete(b.networks, n.NetID)
	b.mu.Unlock()

	if deleted {
		log.Printf("NetID<%s> was deleted, stopped monitoring it", n.NetID)
		return
	}
	b.fail(fmt.Errorf("connection for NetID<%s> closed", n.NetID))
}
