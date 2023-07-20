package main

import (
	"context"
	"fmt"
	"freefrom.space/nobot/api"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/migrate"
	"freefrom.space/nobot/core/rsssource"
	"github.com/carlmjohnson/requests"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"net/http"
	"time"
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
	err := Demo("davidxifeng")
	if err != nil {
		log.Err(err).Msg("demo failed")
	}
}

func Demo(twitterUserID string) error {
	//_ = twt.TwtUserName()
	fp := api.AppFeedParser()
	//mdConverter := md.NewConverter("", true, nil)

	apiBaseURL := "http://localhost:8056"

	var cursorValue string
	for i := 0; i < 256; i++ {
		var resp string
		err := requests.URL(apiBaseURL).
			Pathf("/%s/rss", twitterUserID).
			Param("cursor", cursorValue).
			//Transport(requests.Record(nil, "rr")).
			Handle(requests.ChainHandlers(
				func(response *http.Response) error {
					minID := response.Header.Get("min-id")
					log.Info().Str("min id is resp header", minID).Msg("resp handler")
					if minID != "" {
						cursorValue = minID
					} else {
						cursorValue = ""
					}
					return nil
				},
				requests.ToString(&resp),
			)).
			Fetch(context.Background())
		if err != nil {
			return err
		}
		//fmt.Printf("resp is\n%s", resp)
		feed, err := fp.ParseString(resp)
		if err != nil {
			return err
		}

		if len(feed.Items) == 0 || cursorValue == "" {
			log.Info().
				Int("item count", len(feed.Items)).
				Str("cursor", cursorValue).
				Msg("fetch done")
			return nil
		} else {
			time.Sleep(time.Second * 3)
			l := len(feed.Items)
			fmt.Printf("i is %d, count %d, feeds is\n%v\n", i, len(feed.Items), feed.Items[l-1])
		}
	}

	return nil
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
