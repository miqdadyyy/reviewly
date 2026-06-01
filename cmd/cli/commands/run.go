package commands

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/runner"
	"github.com/Aincrads/go-project-template/cmd/cli/ui"
)

func InitStartCommand(app *runner.App) []*cli.Command {
	return []*cli.Command{
		{
			Name:  "start",
			Usage: "Start HTTP server, worker, and cron scheduler concurrently",
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "foreground",
					Usage: "Start attached instead of daemonizing in the background",
				},
			},
			Action: func(c *cli.Context) error {
				if c.Bool("foreground") {
					return runner.RunAll(app)
				}

				pid, logPath, err := runner.StartBackground(backgroundStartArgs(os.Args[1:]), app.Config)
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintln(c.App.Writer, ui.RenderSuccess(
					"Background app started",
					ui.Field{Label: "PID", Value: fmt.Sprintf("%d", pid)},
					ui.Field{Label: "Log Path", Value: logPath},
				))
				return nil
			},
		},
	}
}

func InitStopCommand() []*cli.Command {
	return []*cli.Command{
		{
			Name:  "stop",
			Usage: "Stop the background CLI process",
			Action: func(c *cli.Context) error {
				if err := runner.StopBackground(); err != nil {
					return err
				}

				_, _ = fmt.Fprintln(c.App.Writer, ui.RenderSuccess("Background app stopped"))
				return nil
			},
		},
	}
}

func InitRestartCommand(app *runner.App) []*cli.Command {
	return []*cli.Command{
		{
			Name:  "restart",
			Usage: "Restart the background CLI process",
			Action: func(c *cli.Context) error {
				pid, logPath, err := runner.RestartBackground(backgroundStartArgs(os.Args[1:]), app.Config)
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintln(c.App.Writer, ui.RenderSuccess(
					"Background app restarted",
					ui.Field{Label: "PID", Value: fmt.Sprintf("%d", pid)},
					ui.Field{Label: "Log Path", Value: logPath},
				))
				return nil
			},
		},
	}
}

func backgroundStartArgs(rawArgs []string) []string {
	result := make([]string, 0, len(rawArgs)+1)
	for _, arg := range rawArgs {
		switch arg {
		case "start", "stop", "restart", "status", "--foreground":
			continue
		default:
			result = append(result, arg)
		}
	}

	result = append(result, "start")
	return result
}
