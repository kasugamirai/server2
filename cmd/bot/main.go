package main

import (
	"os"
	"os/signal"
	"sync"
	"syscall"

	"freefrom.space/nobot/api"
	"freefrom.space/nobot/cmd/server"
	"github.com/rs/zerolog/log"
)

func main() {
	server.ConfigZeroLog()

	wg := sync.WaitGroup{}
	wg.Add(1)
	go func() {
		log.Info().Msg("start bot main")
		api.BotMain()
		wg.Done()
		log.Info().Msg("bot main done")
	}()

	wg.Add(1)
	go func() {
		var gracefulShutdown = make(chan os.Signal, 1)
		signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
		quitting := <-gracefulShutdown

		log.Info().Str("signal", quitting.String()).Msg("Shutdown nostr bot.")
		api.BotStop = true
		if api.CurrentRelayPool != nil {
			for _, r := range api.CurrentRelayPool.Relays {
				_ = r.Close()
				r.ConnectionError = os.ErrClosed
			}
		}

		log.Info().Msg("close all relays in pool done")
		wg.Done()
	}()

	wg.Wait()
	log.Info().Msg("main wait ok, app finished")
}
