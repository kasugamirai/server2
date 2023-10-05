package cmd

import (
	"freefrom.space/nobot/twt"
	_ "github.com/mattn/go-sqlite3"
	"github.com/urfave/cli/v2"
)

var Twt = &cli.Command{
	Name: "twt",
	Usage: `twitter for nostr.
使用说明备忘📝:
1. 获取profile到本地db.
2. 创建对应的nostr账号
3. 发布profile到nostr relay
4. 更新最大n条推文,保存,并发布到relay. 前置条件: 要求profile已经获取.

后续完善流程,简化上层操作.
`,
	//Category: "twitter",
	Flags: []cli.Flag{
		twt.DbFlag,
		twt.VerboseFlag,
	},
	Subcommands: []*cli.Command{
		twt.InitCmd,
		twt.UpsertProfileCmd,
		twt.ProfileListCmd,
		twt.ProfileUpdateCmd,
		twt.TimeLineSimpleCmd,
		twt.TimeLineCheckNewCmd,
		twt.SimplePublishCmd,
		twt.FetchPublishCmd,
		twt.FinalTwtMirrorCmd,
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
