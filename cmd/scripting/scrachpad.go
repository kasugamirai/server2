package main

import (
	"context"
	"fmt"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/migrate"
	"freefrom.space/nobot/core/rsssource"
	"freefrom.space/nobot/twt"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
)

func TwitterByRSS() {

	config := base.GlobalConfig()

	entDrive, _ := base.OpenEntClientWithPGX(config.Config().DbURL)
	client := core.NewClient(core.Driver(entDrive))
	defer func(entClient *core.Client) {
		_ = entClient.Close()
	}(client)

	// 创建/迁移db schema
	err := client.Schema.Create(context.Background(),
		migrate.WithGlobalUniqueID(true),
		migrate.WithDropIndex(true),
		migrate.WithDropColumn(true),
	)
	if err != nil {
		log.Fatal().Err(err).
			Str("db", config.Config().DbURL).
			Msg("Create/migrate db schema failed.")
	}
	ctx := context.Background()
	//err = client.Tag.CreateBulk(
	//	client.Tag.Create().SetName("twitter").SetDesc("mirror twitter account"),
	//	client.Tag.Create().SetName("news").SetDesc("news media"),
	//	client.Tag.Create().SetName("misc").SetDesc("news media"),
	//).
	//	OnConflictColumns(tag.FieldName).DoNothing().
	//	Exec(ctx)
	//if err != nil {
	//	log.Err(err).Msg("create tags error")
	//}

	//rssUrlFormat := "http://localhost:8055/%s/rss"
	//rssUrlFormat := "https://nitter.net/%s/rss" // rss is disabled
	rssUrlFormat := "https://nitter.moomoo.me/%s/rss"

	err = client.RssSource.CreateBulk(
		lo.Map(twitterUsers, func(value string, idx int) *core.RssSourceCreate {
			return client.RssSource.Create().
				SetEnabled(true).
				SetURL(fmt.Sprintf(rssUrlFormat, value)).AddTagIDs(38654705664)
		})...,
	).
		OnConflictColumns(rsssource.FieldURL).
		UpdateNewValues().
		Exec(ctx)
	if err != nil {
		log.Err(err).Send()
	}
}

func main() {
	internal.ConfigZeroLog()

	//TwitterByRSS()
	_ = twt.TwtUserName()
}

var (
	twitterUsers = []string{
		"xkcdComic",
		"NautilusMag",
		"dog_feelings",
		"womenshumor",
		"thesulk",
		"AlpacaAurelius",
		"CarnivoreSapien",
		"adultswim",
		"PHDcomics",
		"TheEconomist",
		"yui8jer",
		"NekonekoJX",
		"shira_mayu1227",
		"ai_maniax",
		"AIVEQ_twt",
		"rkmss_",
		"papi_niconico",
		"NextModels",
		"manu_manyu",
		"coser57900470",
		"coser_BOSS",
		"baiyiziwm",
		"wokanhaoni",
		"IY8NLpYOi4EenpU",
		"FoodNetwork",
		"DelishKitchentv",
		"foodandwine",
		"NoahRyanCo",
		"jeffsatur",
		"PicsOfCuteCats",
		"imgver",
		"CuddlyCutePets",
		"PEOPLEPets",
		"AnimalPlanet",
		"nekoiroiro",
		"newsNZcn",
		"seanwei001",
	}
)
