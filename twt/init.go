package twt

import (
	"context"
	"freefrom.space/nobot/core"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
)

var InitCmd = &cli.Command{
	Name:    "init",
	Aliases: []string{"i"},
	Usage:   "update db schema",
	Action: func(ctx *cli.Context) error {
		client, err := core.Open("sqlite3", "file:data.db?_fk=true")
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(client)
		if err := client.Schema.Create(context.Background()); err != nil {
			log.Err(err).Msg("migrate db failed")
		} else {
			log.Info().Msg("migrate db ok")
		}
		return nil
	},
}
