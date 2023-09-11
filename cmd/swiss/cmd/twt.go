package cmd

import (
	"freefrom.space/nobot/twt"
	_ "github.com/mattn/go-sqlite3"
	"github.com/urfave/cli/v2"
)

var Twt = &cli.Command{
	Name:  "twt",
	Usage: "fetch contents from twitter",
	//Category: "twitter",
	Subcommands: []*cli.Command{
		twt.InitCmd,
		twt.UpsertProfileCmd,
		twt.ProfileListCmd,
		twt.ProfileUpdateCmd,
		twt.TimeLineSimpleCmd,
		twt.TimeLineCheckNewCmd,
		twt.SimplePublishCmd,
		twt.FetchPublishCmd,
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
