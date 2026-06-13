package main

import (
	"flag"
	"io/ioutil"
	"log"
	"os/exec"

	noticeme "github.com/unclamped/noticeme-enhanced"
	"github.com/pelletier/go-toml"
)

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
		if msg.IsHighlight(cfg.Highlights, cfg.Privmsg) {
			c := exec.Command(cfg.Command, msg.String(), msg.Network, msg.Channel, msg.Author, msg.Text)
			if err := c.Run(); err != nil {
				log.Printf("Error running command: %v", err)
			}
		}
	}
}

func main() {
	configPath := flag.String("config", "config.toml", "Path to the configuration file")
	flag.Parse()

	var cfg Config
	data, err := ioutil.ReadFile(*configPath)
	if err != nil {
		log.Fatalf("error reading '%s': %v", *configPath, err)
	}

	if err := toml.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("error parsing '%s': %v", *configPath, err)
	}

	bouncer := noticeme.NewBouncer(cfg.Server, cfg.Username, cfg.Password)

	go monitorMessage(cfg, bouncer.Messages)

	if err := bouncer.Connect(); err != nil {
		panic(err)
	}
}
