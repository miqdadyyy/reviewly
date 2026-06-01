package config

import (
	"flag"
	"github.com/spf13/viper"
	"os"
	"strings"
)

func GetConfig(environment string) Config {
	var config Config

	if flag.Lookup("config") == nil {
		flag.String("config", "-", "config path")
		flag.Parse()
	}

	configPath := flag.Lookup("config").Value.String()

	viper.SetConfigType("yaml")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "__"))
	// Load config from arguments by passing -config /path/to/config.yaml
	if configPath != "-" {
		splittedConfigPath := strings.Split(configPath, "/")
		viper.SetConfigName(splittedConfigPath[len(splittedConfigPath)-1])
		splittedConfigPath = splittedConfigPath[:len(splittedConfigPath)-1]
		viper.AddConfigPath(strings.Join(splittedConfigPath, "/"))
	} else {
		workDir, err := os.Getwd()
		if err != nil {
			panic("Something went wrong when load config")
		}
		viper.SetConfigName(environment)
		viper.AddConfigPath(workDir + "/config")
		viper.AutomaticEnv()
	}

	if err := viper.ReadInConfig(); err != nil && environment == "local" {
		panic("Something went wrong when load config")
	}

	if err := viper.Unmarshal(&config); err != nil {
		panic(err)
	}

	return config
}
