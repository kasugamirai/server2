package main

import (
	"context"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/eve"
	"freefrom.space/nobot/eve/migrate"
	"github.com/rs/zerolog/log"
)

func main() {
	internal.ConfigZeroLog()
	config := internal.GlobalConfig()
	entDrive, _ := base.OpenEntClientWithPGX(config.DbURL)
	entClient := eve.NewClient(eve.Driver(entDrive))
	defer func() { _ = entClient.Close() }()

	// 创建/迁移db schema
	err := entClient.Schema.Create(context.Background(),
		migrate.WithGlobalUniqueID(true),
		migrate.WithDropIndex(true),
		migrate.WithDropColumn(true),
	)
	if err != nil {
		log.Err(err).Msg("migrate failed")
	}
}
