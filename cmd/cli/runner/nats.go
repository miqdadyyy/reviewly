package runner

import (
	"context"
	"fmt"
	"time"

	natsserver "github.com/nats-io/nats-server/v2/server"

	"github.com/miqdadyyy/reviewly/internal/pkg/log"
)

func RunNATS(ctx context.Context, app *App) error {
	embedded := app.Config.WorkerApp.NATS.Embedded
	if !embedded.Enable {
		<-ctx.Done()
		return nil
	}

	logger := log.WithContext(ctx)

	host := embedded.Host
	if host == "" {
		host = "127.0.0.1"
	}

	port := embedded.Port
	if port == 0 {
		port = natsserver.DEFAULT_PORT
	}

	storeDir := embedded.StoreDir
	if storeDir == "" {
		storeDir = "storage/nats"
	}

	server, err := natsserver.NewServer(&natsserver.Options{
		Host:      host,
		Port:      port,
		JetStream: true,
		StoreDir:  storeDir,
	})
	if err != nil {
		return err
	}

	server.SetLoggerV2(&natsLogger{logger: logger}, false, false, false)

	go server.Start()

	if !server.ReadyForConnections(10 * time.Second) {
		return fmt.Errorf("nats server not ready for connections at %s:%d", host, port)
	}

	logger.Infof("NATS server ready for connections at %s:%d", host, port)

	<-ctx.Done()

	server.Shutdown()
	server.WaitForShutdown()
	return nil
}

type natsLogger struct {
	logger log.ILogger
}

func (l *natsLogger) Noticef(format string, v ...any) { l.logger.Infof(format, v...) }
func (l *natsLogger) Warnf(format string, v ...any)   { l.logger.Warnf(format, v...) }
func (l *natsLogger) Fatalf(format string, v ...any)  { l.logger.Errorf(format, v...) }
func (l *natsLogger) Errorf(format string, v ...any)  { l.logger.Errorf(format, v...) }
func (l *natsLogger) Debugf(format string, v ...any)  { l.logger.Debugf(format, v...) }
func (l *natsLogger) Tracef(format string, v ...any)  { l.logger.Debugf(format, v...) }
