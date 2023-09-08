package twt

import (
	"context"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/twitternote"
	"freefrom.space/nobot/core/twitterprofile"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"time"
)

var TimeLineSimpleCmd = &cli.Command{
	Name:    "note-simple",
	Aliases: []string{"ns"},
	Usage:   "fetch notes profiles by user id.",
	Flags: []cli.Flag{
		&cli.StringSliceFlag{
			Name:        "username",
			Aliases:     []string{"u"},
			Required:    true,
			DefaultText: "Chai20230817",
			Usage:       "twitter user name, 可以重复设置,一次获取多位用户的profile",
		},
		&cli.IntFlag{
			Name:    "count",
			Aliases: []string{"c"},
			Value:   5,
			Usage:   "max fetch count",
		},
	},
	Action: func(cliCtx *cli.Context) error {
		// open db
		dbClient, err := core.Open(sqliteDriver, sqliteDataSource)
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)

		// login twitter api
		scraper, err := LoginWithPredefined()
		if err != nil {
			return err
		}

		// fetch profiles and save to db
		userNameList := cliCtx.StringSlice("username")
		maxCount := cliCtx.Int("count")
		for _, userName := range userNameList {
			if err := FetchTwitterToLocal(dbClient, scraper, userName, maxCount); err != nil {
				log.Err(err).
					Str("username", userName).
					Msg("fetch profile failed")
			}
			time.Sleep(time.Second * 1)
		}
		return nil
	},
}

var TimeLineCheckNewCmd = &cli.Command{
	Name:    "note-update",
	Aliases: []string{"nu"},
	Usage:   "fetch all active target twitter account top n note one by one.",
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:    "count",
			Aliases: []string{"c"},
			Value:   3,
			Usage:   "max fetch count",
		},
		&cli.BoolFlag{
			Name:    "all",
			Aliases: []string{"a"},
			Usage:   "load all known profile",
		},
	},
	Action: func(cliCtx *cli.Context) error {
		showAll := cliCtx.Bool("all")
		maxCount := cliCtx.Int("count")

		// open db
		dbClient, err := core.Open(sqliteDriver, sqliteDataSource)
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)
		ctx := context.Background()

		pq := dbClient.TwitterProfile.Query()

		if !showAll {
			pq.Where(twitterprofile.ActiveEQ(true))
		}

		profileList, err := pq.
			All(ctx)
		if err != nil {
			return err
		}

		totalNoteCount, err := dbClient.TwitterNote.Query().Count(context.Background())
		if err != nil {
			return err
		}
		log.Info().
			Int("user count", len(profileList)).
			Int("check count", maxCount).
			Int("current note count", totalNoteCount).
			Msg("check new notes")

		scraper, err := LoginWithPredefined()
		if err != nil {
			return err
		}

		for _, profile := range profileList {
			// 更新profile?
			// 获取最新几条推文
			// 获取属于profile的新推文数量,并记录到获取历史中,这样还可以统计📉推主更新频率
			log.Info().
				Str("display name", profile.Name).
				Str("user name", profile.UserName).
				Int("profile note count", profile.TwitterCount).
				Int("followers count", profile.FollowersCount).
				Msg("check new tweets")
			if err := FetchTwitterToLocal(dbClient, scraper, profile.UserName, maxCount); err != nil {
				log.Err(err).
					Str("username", profile.UserName).
					Msg("fetch profile failed")
			}
			time.Sleep(time.Second * 2)
		}

		newTotalNoteCount, err := dbClient.TwitterNote.Query().Count(context.Background())
		if err != nil {
			return err
		}
		log.Info().
			Int("current note count", newTotalNoteCount).
			Int("new note count", newTotalNoteCount-totalNoteCount).
			Msg("fetch all profile done")

		return nil
	},
}

const (
	sqliteDriver     = "sqlite3"
	sqliteDataSource = "file:data.db?_fk=true"
)

var SimplePublishCmd = &cli.Command{
	Name:    "note-publish",
	Aliases: []string{"np"},
	Usage:   "publish all un published notes",
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:    "count",
			Aliases: []string{"c"},
			Value:   3,
			Usage:   "publish top n count",
		},
		&cli.BoolFlag{
			Name:    "all",
			Aliases: []string{"a"},
			Usage:   "load all known profile",
		},
	},
	Action: func(cliCtx *cli.Context) error {
		showAll := cliCtx.Bool("all")
		maxCount := cliCtx.Int("count")

		// open db
		dbClient, err := core.Open(sqliteDriver, sqliteDataSource)
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)
		ctx := context.Background()

		pq := dbClient.TwitterProfile.Query()

		if !showAll {
			pq.Where(twitterprofile.ActiveEQ(true),
				twitterprofile.PublishNostrEQ(true),
			)
		}

		profileList, err := pq.
			All(ctx)
		if err != nil {
			return err
		}

		totalNoteCount, err := dbClient.TwitterNote.Query().Count(context.Background())
		if err != nil {
			return err
		}
		log.Info().
			Int("user count", len(profileList)).
			Int("check count", maxCount).
			Int("current note count", totalNoteCount).
			Msg("publish notes")

		for _, profile := range profileList {
			log.Info().
				Str("display name", profile.Name).
				Str("user name", profile.UserName).
				Int("profile note count", profile.TwitterCount).
				Int("followers count", profile.FollowersCount).
				Msg("publish to nostr")

			noteList, err := dbClient.TwitterNote.Query().
				Where(twitternote.UserIDEQ(profile.UserID),
					twitternote.EventIDIsNil()).
				Limit(maxCount).
				All(ctx)
			if err != nil {
				return err
			}

			// one pool for one profile
			relayPool := nostr.NewSimplePool(context.Background())

			for _, note := range noteList {

				content := note.Text
				for _, photoURL := range note.PhotoUrls {
					content += " " + photoURL
				}

				textEvent := &nostr.Event{
					CreatedAt: nostr.Now(),
					Kind:      nostr.KindTextNote,
					Tags:      make(nostr.Tags, 0),
					Content:   content,
				}

				_ = textEvent.Sign(profile.PrivateKeyHex)
				log.Info().
					Str("e", textEvent.String()).
					Msg("event")

				status, err := PublishSignedEventToRelay(context.Background(),
					relayPool, "wss://dev.freerelay.xyz", textEvent)
				if err != nil {
					return err
				}

				_ = dbClient.TwitterNote.UpdateOne(note).
					SetEventID(textEvent.ID).
					SetEvent(textEvent.String()).
					SetPublishedAt(textEvent.CreatedAt.Time()).
					Exec(context.Background())

				log.Info().
					Str("text", note.Text).
					Str("status", status.String()).
					Str("name", note.UserName).
					Str("event id", textEvent.ID).
					Msg("publish note to nostr")
			}

			time.Sleep(time.Second * 1)
		}

		return nil
	},
}
