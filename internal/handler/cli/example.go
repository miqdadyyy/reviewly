package cli

import (
	"fmt"

	"github.com/urfave/cli/v2"
)

func (h *Handler) HandleExample(ctx *cli.Context) error {
	fmt.Println("Hello World")
	return nil
}
