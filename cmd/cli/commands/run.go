package commands

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"

	"github.com/Aincrads/go-project-template/cmd/cli/runner"
)

func InitRunCommand(app *runner.App) []*cli.Command {
	return []*cli.Command{
		{
			Name:  "run",
			Usage: "Run HTTP server, worker, and cron scheduler concurrently",
			Flags: []cli.Flag{
				&cli.BoolFlag{
					Name:  "foreground",
					Usage: "Run attached instead of daemonizing in the background",
				},
			},
			Action: func(c *cli.Context) error {
				if c.Bool("foreground") {
					return runner.RunAll(app)
				}

				pid, logPath, err := runner.StartBackground(backgroundRunArgs(os.Args[1:]), app.Config)
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintf(c.App.Writer, "started background process pid=%d log=%s\n", pid, logPath)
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

				_, _ = fmt.Fprintln(c.App.Writer, "stopped background process")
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
				pid, logPath, err := runner.RestartBackground(backgroundRunArgs(os.Args[1:]), app.Config)
				if err != nil {
					return err
				}

				_, _ = fmt.Fprintf(c.App.Writer, "restarted background process pid=%d log=%s\n", pid, logPath)
				return nil
			},
		},
	}
}

func backgroundRunArgs(rawArgs []string) []string {
	result := make([]string, 0, len(rawArgs)+1)
	for _, arg := range rawArgs {
		switch arg {
		case "run", "stop", "restart", "--foreground":
			continue
		default:
			result = append(result, arg)
		}
	}

	result = append(result, "run")
	return result
}
