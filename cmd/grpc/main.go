package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/logger"
	"google.golang.org/grpc"

	grpcmiddleware "github.com/Aincrads/go-project-template/internal/middleware/grpc"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/graceful"
)

func main() {
	fatalChan := make(chan error)
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}
	cfg := config.GetConfig(environment)

	address := fmt.Sprintf("%s:%d", cfg.GrpcApp.Host, cfg.GrpcApp.Port)
	listener, err := graceful.Listen(address)
	if err != nil {
		logger.Errorf("Failed to listen (%s) with err: %s", address, err.Error())
		return
	}

	var server = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			grpcmiddleware.AttachMetadataInterceptor,
		),
	) // Initialize all services
	InitializeServices(server)

	// Listen for application
	go func() {
		if err := server.Serve(listener); err != nil {
			fatalChan <- err
		}
	}()

	// Graceful shutdown
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)
	select {
	case <-term:
		logger.Error("SigTerm Detected")
	case err := <-fatalChan:
		logger.Error("Failed to run application", err.Error())
	}
}
