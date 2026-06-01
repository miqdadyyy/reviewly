package main

import (
	"fmt"
	"log"
	"os"

	"github.com/urfave/cli/v2"
)

func main() {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	commands := InitializeCommands()

	app := &cli.App{
		Name:     fmt.Sprintf("Application CLI on %s environment", environment),
		Commands: commands,
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
