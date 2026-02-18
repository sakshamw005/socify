package main

import (
	"fmt"
	"time"

	"github.com/sakshamw005/socify-forwarder/internal/config"
	"github.com/sakshamw005/socify-forwarder/internal/identity"
	"github.com/sakshamw005/socify-forwarder/internal/logger"
	"github.com/sakshamw005/socify-forwarder/internal/transport"
)

func main() {
	log := logger.New()

	log.Info("Starting SOCify Forwarder...")

	cfg, err := config.Load("configs/forwarder.yaml")
	if err != nil {
		log.Fatal("Failed to load config: " + err.Error())
	}

	id, err := identity.LoadOrCreate(cfg.Agent.Name)
	if err != nil {
		log.Fatal("Failed to initialize agent identity: " + err.Error())
	}

	log.Info(fmt.Sprintf("Agent ID: %s Host: %s", id.AgentID, id.Hostname))
	client := transport.NewClient(cfg.Master.URL, cfg.Master.APIKey, log)

	for {
		log.Info("Forwarder heartbeat OK. Ready to send events...")
		err := client.Ping(id.AgentID)
		if err != nil {
			log.Error("Ping failed: " + err.Error())
		}

		time.Sleep(10 * time.Second)
	}
}
