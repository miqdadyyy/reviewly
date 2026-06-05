package main

import (
	"context"

	"github.com/miqdadyyy/reviewly/cmd/cli/runner"
)

func main() {
	//environment := os.Getenv("APP_ENV")
	//if environment == "" {
	//	environment = "local"
	//}
	app := InitApp()

	//go runner.RunWorker(context.Background(), app)

	if err := runner.RunHTTP(context.Background(), app); err != nil {
		panic(err)
	}

	//commands := InitializeCommands()
	//
	//app := &cli.App{
	//	Name:     fmt.Sprintf("Application CLI on %s environment", environment),
	//	Commands: commands,
	//}
	//
	//if err := app.Run(os.Args); err != nil {
	//	_, _ = fmt.Fprintln(os.Stderr, ui.RenderError(err.Error()))
	//	os.Exit(1)
	//}
}
