package cmd

import (
	"context"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/twt"
	_ "github.com/mattn/go-sqlite3"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"time"
)

var Twt = &cli.Command{
	Name:  "twt",
	Usage: "fetch contents from twitter",
	//Category: "twitter",
	Subcommands: []*cli.Command{
		{
			Name:    "init-db",
			Aliases: []string{"id"},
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
		},
		{
			Name:    "profile",
			Aliases: []string{"p"},
			Usage:   "fetch profile by user name",
			Flags: []cli.Flag{
				&cli.StringSliceFlag{
					Name:        "user_name",
					Aliases:     []string{"u"},
					Required:    true,
					DefaultText: "Chai20230817",
					Usage:       "twitter user name, 可以重复设置,一次获取多位用户的profile",
				},
			},
			Action: func(cliCtx *cli.Context) error {
				// open db
				dbClient, err := core.Open("sqlite3", "file:data.db?_fk=true")
				if err != nil {
					return err
				}
				defer func(client *core.Client) {
					_ = client.Close()
				}(dbClient)

				// login twitter api
				scraper, err := twt.LoginWithPredefined()
				if err != nil {
					return err
				}

				// fetch profiles and save to db
				userNameList := cliCtx.StringSlice("user_name")
				for _, userName := range userNameList {
					if err := twt.FetchProfileToLocal(dbClient, scraper, userName); err != nil {
						log.Err(err).
							Str("username", userName).
							Msg("upsert profile failed")
					}
					time.Sleep(time.Second * 1)
				}
				return nil
			},
		},
		{
			Name:    "note",
			Aliases: []string{"n"},
			Usage:   "fetch notes profiles by user id.",
			Flags: []cli.Flag{
				&cli.StringSliceFlag{
					Name:        "user_name",
					Aliases:     []string{"u"},
					Required:    true,
					DefaultText: "Chai20230817",
					Usage:       "twitter user name, 可以重复设置,一次获取多位用户的profile",
				},
				&cli.IntFlag{
					Name:    "count",
					Aliases: []string{"c"},
					Value:   5,
					Usage:   "fetch count",
				},
			},
			Action: func(cliCtx *cli.Context) error {
				// open db
				dbClient, err := core.Open("sqlite3", "file:data.db?_fk=true")
				if err != nil {
					return err
				}
				defer func(client *core.Client) {
					_ = client.Close()
				}(dbClient)

				// login twitter api
				scraper, err := twt.LoginWithPredefined()
				if err != nil {
					return err
				}

				// fetch profiles and save to db
				userNameList := cliCtx.StringSlice("user_name")
				maxCount := cliCtx.Int("count")
				for _, userName := range userNameList {
					if err := twt.FetchTwitterToLocal(dbClient, scraper, userName, maxCount); err != nil {
						log.Err(err).
							Str("username", userName).
							Msg("fetch profile failed")
					}
					time.Sleep(time.Second * 1)
				}
				return nil
			},
		},
		{
			Name:    "dev",
			Aliases: []string{"d"},
			Usage:   "api usage sample",
			Action: func(cliCtx *cli.Context) error {
				return nil
			},
		},
	},
}
