package main

import (
	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/commands"
)

func InitializeCommands() []*cli.Command {
	app := InitApp()

	cmd := make([]*cli.Command, 0)
	cmd = append(cmd, commands.InitStartCommand(app)...)
	cmd = append(cmd, commands.InitStopCommand()...)
	cmd = append(cmd, commands.InitRestartCommand(app)...)
	cmd = append(cmd, commands.InitStatusCommand(app)...)
	cmd = append(cmd, commands.InitExampleCommand(app.CLIHandler)...)

	return cmd
}
