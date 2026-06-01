package commands

import (
	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/runner"
)

func InitRunCommand(app *runner.App) []*cli.Command {
	return []*cli.Command{
		{
			Name:  "run",
			Usage: "Run HTTP server, worker, and cron scheduler concurrently",
			Action: func(c *cli.Context) error {
				return runner.RunAll(app)
			},
		},
	}
}
