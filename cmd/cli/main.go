package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/ui"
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
		_, _ = fmt.Fprintln(os.Stderr, ui.RenderError(err.Error()))
		os.Exit(1)
	}
}
