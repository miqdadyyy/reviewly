package main

import (
	"context"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/logger"

	"github.com/Aincrads/go-project-template/internal/pkg/config"
)

func main() {
	fatalChan := make(chan error)
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	cfg := config.GetConfig(environment)

	pubSubClient := provider.ProvidePubSub(cfg)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	InitializeConsumers(pubSubClient)

	err := pubSubClient.Start(ctx)
	if err != nil {
		logger.Error("Failed to run worker: ", err.Error())
		return
	}

	// Graceful shutdown
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)
	select {
	case <-term:
		logger.Error("SigTerm Detected")
		cancel()
		if err = pubSubClient.Stop(ctx); err != nil {
			logger.Error("Failed to stop worker: ", err.Error())
		}
		logger.Info("Finished")
	case err := <-fatalChan:
		logger.Error("Failed to run application", err.Error())
	}
}
