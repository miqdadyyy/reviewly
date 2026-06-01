package commands

import (
	"github.com/urfave/cli/v2"

	clihandler "github.com/Aincrads/go-project-template/internal/handler/cli"
)

func InitExampleCommand(h *clihandler.Handler) []*cli.Command {
	return []*cli.Command{
		{
			Name:   "example:execute",
			Usage:  "Just for create example for cli command",
			Action: h.HandleExample,
		},
	}
}
