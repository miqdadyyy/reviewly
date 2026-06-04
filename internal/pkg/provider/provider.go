package provider

import (
	"context"
	"os"

	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/providers/fileprovider"
	"github.com/miqdadyyy/flaggo/providers/redisprovider"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/cache"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/encryption"
	internaljwt "github.com/miqdadyyy/reviewly/internal/pkg/jwt"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub/nats_jetstream"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
)

func ProvideConfig() config.Config {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	return config.GetConfig(environment)
}

func ProvideValidator() *validator.Validator {
	return validator.NewValidator()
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
	case constant.WorkerProviderNATS:
		return nats_jetstream.NewNATSJetStreamPubSub(cfg)
	}

	panic("Invalid PubSub provider")
}

func ProvideEncryptionProvider(cfg config.Config) encryption.IEncryptionProvider {
	return encryption.NewAESEncryptionProvider(cfg)
}

func ProvideJWTClient(cfg config.Config) internaljwt.IJWTClient {
	return internaljwt.NewJWTClient(cfg.JWT)
}

// ProvideCache returns a Redis-backed cache, or nil when Redis is not
// configured or unreachable. Consumers must treat a nil cache as "caching
// disabled" rather than failing, so an absent Redis never blocks startup.
func ProvideCache(cfg config.Config) cache.ICache {
	if cfg.Redis.Connection == "" {
		return nil
	}
	client, err := cache.ConnectRedisCache(cfg.Redis)
	if err != nil {
		log.Errorf("cache disabled: failed to connect to redis: %s", err.Error())
		return nil
	}
	return client
}
