package repository

import "gorm.io/gorm"

type Config struct {
	Transaction *gorm.DB
	Preload     string
	Table       string
	PreloadArgs []any
}

type Options func(config *Config)

func NewRepositoryConfig(opts ...Options) *Config {
	config := &Config{}

	for _, opt := range opts {
		opt(config)
	}

	return config
}

func WithTransaction(tx *gorm.DB) Options {
	return func(config *Config) {
		config.Transaction = tx
	}
}

func WithPreload(preload string, args ...any) Options {
	return func(config *Config) {
		config.Preload = preload
		config.PreloadArgs = args
	}
}

func WithTable(table string) Options {
	return func(config *Config) {
		config.Table = table
	}
}
