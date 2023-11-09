package main

import (
	"flag"
	"io/ioutil"
	"log"
	"os/exec"

	"git.sixfoisneuf.fr/noticeme"
	"github.com/pelletier/go-toml"
)

type Config struct {
	Server   string
	Username string
	Password string

	Highlights []string
	Command    string
}

func monitorMessage(hl []string, cmd string, c chan noticeme.Message) {
	for msg := range c {
		if msg.IsHighlight(hl) {
			c := exec.Command(cmd, msg.String())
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

	go monitorMessage(cfg.Highlights, cfg.Command, bouncer.Messages)

	if err := bouncer.Connect(); err != nil {
		panic(err)
	}
}
