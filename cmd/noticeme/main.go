package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/pelletier/go-toml"
	noticeme "github.com/unclamped/noticeme-enhanced"
)

const commandTimeout = 30 * time.Second

type Config struct {
	Server   string
	Username string
	Password string

	Highlights []string
	Command    string
	Privmsg    bool
}

func monitorMessage(cfg Config, c chan noticeme.Message) {
	for msg := range c {
		if !msg.IsHighlight(cfg.Highlights, cfg.Privmsg) {
			continue
		}
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		cmd := exec.CommandContext(ctx, cfg.Command, msg.String(), msg.Network, msg.Channel, msg.Author, msg.Text)
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			log.Printf("Error running command: %v: %s", err, out)
		}
	}
}

func main() {
	configPath := flag.String("config", "config.toml", "Path to the configuration file")
	flag.Parse()

	var cfg Config
	data, err := os.ReadFile(*configPath)
	if err != nil {
		log.Fatalf("error reading '%s': %v", *configPath, err)
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("error parsing '%s': %v", *configPath, err)
	}

	bouncer := noticeme.NewBouncer(cfg.Server, cfg.Username, cfg.Password)

	go monitorMessage(cfg, bouncer.Messages)

	// Connect only returns once a connection is lost; exit non-zero so the
	// container restart policy reconnects everything from a clean state.
	log.Fatalf("bouncer: %v", bouncer.Connect())
}
