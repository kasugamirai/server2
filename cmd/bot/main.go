package main

import (
	"freefrom.space/nobot/api"
	"freefrom.space/nobot/cmd/server"
	"github.com/rs/zerolog/log"
)

func main() {
	server.ConfigZeroLog()

	api.BotMain()
	log.Info().Msg("main wait ok, app finished")
}
