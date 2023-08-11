package cmd

import (
	"context"
	"freefrom.space/nobot/core"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
)

var Twt = &cli.Command{
	Name:  "twt",
	Usage: "fetch notes profiles by user id.",
	//Category: "twitter",
	Subcommands: []*cli.Command{
		{
			Name:    "link-nostr",
			Aliases: []string{"ln"},
			Usage:   "fetch notes profiles by user id.",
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
				}

				log.Info().Msg("finished")
				return nil
			},
		},
		{
			Name:    "fetch-profile",
			Aliases: []string{"fp"},
			Usage:   "fetch notes profiles by user id.",
		},
		{
			Name:    "fetch-note",
			Aliases: []string{"fn"},
			Usage:   "fetch notes profiles by user id.",
		},
	},
}
