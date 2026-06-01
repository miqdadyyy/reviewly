package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/logger"
	"github.com/rizalgowandy/cronx"
	"github.com/rizalgowandy/cronx/interceptor"

	"github.com/Aincrads/go-project-template/internal/middleware/cron"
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

	cronMiddleware := cronx.Chain(
		interceptor.RequestID,
		interceptor.Recover(),
		interceptor.DefaultWorkerPool(),
		cron.LoggerInterceptor(),
	)

	cronManager := cronx.NewManager(
		cronx.WithInterceptor(cronMiddleware),
	)

	defer cronManager.Stop()

	InitializeJobs(cronManager)

	server, err := cronx.NewServer(cronManager, fmt.Sprintf("%s:%d", cfg.CronApp.Host, cfg.CronApp.Port))
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Printf("app name: %s Cron - environment: %s", cfg.App.Name, environment)

	go func() {
		err := graceful.Serve(fmt.Sprintf("%s:%d", cfg.CronApp.Host, cfg.CronApp.Port), server.Handler)
		if err != nil {
			fatalChan <- err
		}
	}()

	// Check For Interupt Signal
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)
	select {
	case <-term:
		logger.Error("Signal terminate detected")
	case err := <-fatalChan:
		logger.Error("Application failed to run because ", err.Error())
		os.Exit(1)
	}
}
