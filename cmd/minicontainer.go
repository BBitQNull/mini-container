//go:build linux

package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BBitQNull/mini-container/container/continit"
	"github.com/BBitQNull/mini-container/container/run"
	"github.com/urfave/cli/v2"
)

func main() {
	app := &cli.App{
		Name:  "mini-container",
		Usage: "mini docker ^-^",
		Commands: []*cli.Command{
			{
				Name:    "run",
				Aliases: []string{"r"},
				Usage:   "run image",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "hostname",
						Value: "mini-container",
						Usage: "Hostname of container",
					},
				},
				Action: func(ctx *cli.Context) error {
					cmd := ctx.Args().Slice()
					hostname := ctx.String("hostname")
					cmdArg := []string{"init", "--hostname", hostname}
					cmdArg = append(cmdArg, cmd...)
					err := run.NewCmdRunner().Run("/proc/self/exe", cmdArg...)
					if err != nil {
						return fmt.Errorf("run action error: %w", err)
					}
					return nil
				},
			},
			{
				Name:  "init",
				Usage: "init mini-container",
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:  "hostname",
						Value: "mini-container",
						Usage: "Hostname of container",
					},
				},
				Action: func(ctx *cli.Context) error {
					hostname := ctx.String("hostname") // 直接拿到传过来的值
					cmdArgs := ctx.Args().Slice()
					err := continit.NewContainerInit().Init(hostname, cmdArgs...)
					if err != nil {
						return fmt.Errorf("init action error: %w", err)
					}
					return nil
				},
			},
		},
	}
	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
