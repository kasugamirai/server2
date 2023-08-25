package main

import (
	"os"

	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/cmd/swiss/cmd"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
)

func main() {
	internal.ConfigZeroLog()
	app := &cli.App{
		Usage: "A nostr toolkit.",
		Commands: []*cli.Command{
			cmd.Twt,
			cmd.Api,
			cmd.ToolkitCli,
			cmd.UiCli,
		},
	}
	if err := app.Run(os.Args); err != nil {
		log.Fatal().Err(err).Msg("error")
	}
}
