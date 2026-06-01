package commands

import (
	"fmt"

	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/runner"
	"github.com/Aincrads/go-project-template/cmd/cli/ui"
)

func InitStatusCommand(app *runner.App) []*cli.Command {
	return []*cli.Command{
		{
			Name:  "status",
			Usage: "Show background CLI process status and resource usage",
			Action: func(c *cli.Context) error {
				status, err := runner.GetStatus(app.Config)
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintln(c.App.Writer, ui.RenderStatus(status))
				return nil
			},
		},
	}
}
