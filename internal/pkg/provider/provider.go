package provider

import (
	"context"
	"os"

	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/providers/fileprovider"
	"github.com/miqdadyyy/flaggo/providers/redisprovider"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/encryption"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/nats_jetstream"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/nsq"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub/redis"
)

func ProvideConfig() config.Config {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	return config.GetConfig(environment)
}

func ProvideFlaggo(cfg config.Config) *flaggo.Flaggo {
	var flaggoProvider flaggo.Provider
	var err error
	if cfg.Flaggo.Provider == "redis" {
		flaggoProvider, err = redisprovider.New(redisprovider.Options{
			Addr:     cfg.Flaggo.Redis.Connection,
			Database: cfg.Flaggo.Redis.Database,
			Prefix:   cfg.Flaggo.Redis.Prefix,
		})
	} else {
		flaggoProvider, err = fileprovider.New(fileprovider.Options{
			Path: cfg.Flaggo.File.Path,
		})
	}

	if err != nil {
		panic(err)
	}

	var configs []flaggo.Config

	if cfg.Flaggo.Auth.Enabled {
		configs = append(
			configs,
			flaggo.Config{Username: cfg.Flaggo.Auth.Username, Password: cfg.Flaggo.Auth.Password},
		)
	}

	flaggoClient := flaggo.New(flaggoProvider, configs...)

	if err = flaggoClient.Populate(context.Background(), []string{
		"example",
	}); err != nil {
		panic(err)
	}

	return flaggoClient
}

func ProvidePubSub(cfg config.Config) pubsub.IPubSub {
	switch cfg.WorkerApp.Provider {
	case constant.WorkerProviderNSQ:
		return nsq.NewNSQPubSub(cfg)
	case constant.WorkerProviderRedis:
		return redis.NewRedisPubSub(cfg)
	case constant.WorkerProviderNATS:
		return nats_jetstream.NewNATSJetStreamPubSub(cfg)
	}

	panic("Invalid PubSub provider")
}

func ProvideEncryptionProvider(cfg config.Config) encryption.IEncryptionProvider {
	return encryption.NewAESEncryptionProvider(cfg)
}
