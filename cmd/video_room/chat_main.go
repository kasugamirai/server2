package main

import (
	"os"

	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"

	"freefrom.space/nobot/cmd/video_room/chat"
)

func main() {
	app := &cli.App{
		Usage: "FreeFrom video chat room server",
		Commands: []*cli.Command{
			chat.ServiceCmd,
			chat.DevCmd,
		},
	}
	if err := app.Run(os.Args); err != nil {
		log.Fatal().Err(err).Msg("error")
	}
}
