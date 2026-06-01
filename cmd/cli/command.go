package main

import (
	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/commands"
)

func InitializeCommands() []*cli.Command {
	h := InitHandler()

	cmd := make([]*cli.Command, 0)
	cmd = append(cmd, commands.InitExampleCommand(h)...)

	return cmd
}
