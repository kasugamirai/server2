package twt

import (
	"context"
	"fmt"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/twitternote"
	"freefrom.space/nobot/core/twitterprofile"
	twitterscraper "github.com/n0madic/twitter-scraper"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"gopkg.in/yaml.v3"
	"math/rand"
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
		&cli.StringSliceFlag{
			Name:     "relay",
			Aliases:  []string{"r"},
			Required: true,
			Usage:    "target relay list, 可以重复设置. wss://freerelay.xyz",
		},
		&cli.IntFlag{
			Name:    "count",
			Aliases: []string{"c"},
			Value:   5,
			Usage:   "max fetch count",
		},
		&cli.BoolFlag{
			Name:    "verbose",
			Aliases: []string{"v"},
			Value:   false,
			Usage:   "show verbose log",
		},
		DbFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		userNameList := cliCtx.StringSlice("username")
		maxCount := cliCtx.Int("count")
		verbose := cliCtx.Bool("verbose")
		dataFile := cliCtx.String("db")

		// open db
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
		if verbose {
			dbClient = dbClient.Debug()
		}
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
		for _, userName := range userNameList {
			if err := FetchTwitterToLocal(dbClient, scraper, userName, maxCount); err != nil {
				log.Err(err).
					Str("username", userName).
					Msg("fetch twitter notes failed")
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
		DbFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		showAll := cliCtx.Bool("all")
		maxCount := cliCtx.Int("count")
		dataFile := cliCtx.String("db")

		// open db
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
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
	sqliteDriver = "sqlite3"
)

func SqliteDataSourceByFile(filename string) string {
	return fmt.Sprintf("file:%s?_fk=true", filename)
}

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
		DbFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		showAll := cliCtx.Bool("all")
		maxCount := cliCtx.Int("count")
		relayList := cliCtx.StringSlice("relay")
		dataFile := cliCtx.String("db")

		// open db
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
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

		for _, profile := range profileList {
			noteList, err := dbClient.TwitterNote.Query().
				Where(twitternote.UserIDEQ(profile.UserID),
					twitternote.EventIDIsNil()).
				Limit(maxCount).
				All(ctx)
			if err != nil {
				return err
			}

			// one pool for one profile, or else there may be error from relay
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

				publishOK, err := PublishSignedEventToRelay(context.Background(),
					relayPool, relayList, textEvent)
				if err != nil {
					return err
				}

				if publishOK {
					_ = dbClient.TwitterNote.UpdateOne(note).
						SetEventID(textEvent.ID).
						SetEvent(textEvent.String()).
						SetPublishedAt(textEvent.CreatedAt.Time()).
						Exec(context.Background())

					log.Info().
						Str("text", note.Text).
						Bool("publishOK", publishOK).
						Str("name", note.UserName).
						Str("event id", textEvent.ID).
						Msg("publish note to nostr")
				}
			}

			CloseRelayPool(relayPool)
			time.Sleep(time.Second * 1)
		}

		return nil
	},
}

var (
	BirdMirrorTargetRelay = []string{
		"wss://dev.freerelay.xyz",
	}
)

var (
	DbFlag = &cli.StringFlag{
		Name:    "db",
		Aliases: []string{"d"},
		Value:   "data.db",
		Usage:   "local sqlite database file",
	}

	VerboseFlag = &cli.BoolFlag{
		Name:    "verbose",
		Aliases: []string{"v"},
		Value:   false,
		Usage:   "show verbose log",
	}
	RelayFlag = &cli.StringSliceFlag{
		Name:     "relay",
		Aliases:  []string{"r"},
		Required: true,
		Usage:    "target relay list, 可以重复设置. wss://freerelay.xyz",
	}
)

var FetchPublishCmd = &cli.Command{
	Name:    "fetch-publish",
	Aliases: []string{"fp"},
	Usage: `fetch from twitter and publish to nostr, name and count required.
执行间隔在上一层任务编排时指定参数.
`,
	Flags: []cli.Flag{
		DbFlag,
		&cli.IntFlag{
			Name:    "count",
			Aliases: []string{"c"},
			Value:   3,
			Usage:   "fetch and save publish max n count",
		},
		RelayFlag,
		&cli.StringSliceFlag{
			Name:     "username",
			Aliases:  []string{"u"},
			Required: true,
			Usage:    "twitter user name, 可以重复设置,一次处理多位用户的profile",
		},
		&cli.BoolFlag{
			Name:    "migrate",
			Aliases: []string{"m"},
			Value:   false,
			Usage:   "run db migrate on startup",
		},
	},
	Action: func(cliCtx *cli.Context) error {
		userNameList := cliCtx.StringSlice("username")
		maxCount := cliCtx.Int("count")
		verbose := cliCtx.Bool("verbose")
		migrate := cliCtx.Bool("migrate")
		relayList := cliCtx.StringSlice("relay")
		dataFile := cliCtx.String("db")

		// open db
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
		if err != nil {
			log.Err(err).Msg("open data file failed")
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)
		if verbose {
			dbClient = dbClient.Debug()
		}
		if migrate {
			if err := dbClient.Schema.Create(context.Background()); err != nil {
				log.Err(err).Msg("migrate db failed")
			} else {
				log.Info().Msg("migrate db ok")
			}
		}
		ctx := context.Background()
		pq := dbClient.TwitterProfile.Query()

		profileList, err := pq.
			Where(twitterprofile.UserNameIn(userNameList...)).
			All(ctx)
		if err != nil {
			return err
		}

		if len(profileList) < len(userNameList) {
			log.Warn().Msg("not all username in args found in profile table")
		}

		// login twitter api
		scraper, err := LoginWithPredefined()
		if err != nil {
			return err
		}
		for _, profile := range profileList {
			log.Info().
				Str("display name", profile.Name).
				Str("user name", profile.UserName).
				Int("profile note count", profile.TwitterCount).
				Int("followers count", profile.FollowersCount).
				Msg("publish to nostr")

			noteList, err := FetchTwitterNotes(dbClient, scraper, profile, maxCount)
			if err != nil {
				return err
			}
			// one pool for one profile, or else there may be error from relay
			relayPool := nostr.NewSimplePool(context.Background())
			for _, note := range noteList {
				textEvent := NoteToEvent(note, profile)
				publishOK, err := PublishSignedEventToRelay(context.Background(),
					relayPool, relayList, textEvent)
				if err != nil {
					log.Err(err).Msg("publish text note event failed")
					continue
				}
				if publishOK {
					// TODO 记录详细的发布结果
					_ = dbClient.TwitterNote.UpdateOne(note).
						SetEventID(textEvent.ID).
						SetEvent(textEvent.String()).
						SetPublishedAt(textEvent.CreatedAt.Time()).
						Exec(context.Background())

					log.Info().
						Str("text", note.Text).
						Bool("publishOK", publishOK).
						Str("name", note.UserName).
						Str("event id", textEvent.ID).
						Msg("publish note to nostr ok")
				}
			}
			CloseRelayPool(relayPool)
			time.Sleep(time.Second * 1)
		}

		return nil
	},
}

func NoteToEvent(note *core.TwitterNote,
	profile *core.TwitterProfile) *nostr.Event {
	content := note.Text
	for _, photoURL := range note.PhotoUrls {
		content += " " + photoURL
	}
	for _, videoURL := range note.VideoUrls {
		content += " " + videoURL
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

	return textEvent
}

func FetchTwitterNotes(dbClient *core.Client,
	scraper *twitterscraper.Scraper,
	twtProfile *core.TwitterProfile,
	maxTweets int) ([]*core.TwitterNote, error) {

	ctx := context.Background()
	fetchedCount := 0

	fetchedTime := time.Now()

	var thisFetchedNoteIDList []string

	for note := range scraper.GetTweets(ctx, twtProfile.UserName, maxTweets) {
		if note.Error != nil {
			log.Err(note.Error).Msg("get tweets failed")
			break
		}
		rawYamlStr, err := yaml.Marshal(note)
		if err != nil {
			log.Err(err).Msg("note to yaml failed")
			rawYamlStr = make([]byte, 0)
		}

		thisFetchedNoteIDList = append(thisFetchedNoteIDList, note.ID)

		fetchedCount += 1
		log.Info().
			Str("id", note.ID).
			Str("text", note.Text).
			Str("name", note.Name).
			Int("count", fetchedCount).
			Time("post at", note.TimeParsed).
			Msg("[new twitter fetched]")

		noteCreator := dbClient.TwitterNote.Create().
			SetID(note.ID).
			SetFetchedAt(fetchedTime).
			SetRawYaml(string(rawYamlStr)).
			SetUserID(note.UserID).
			SetUserName(note.Username).
			SetText(note.Text).
			SetConversationID(note.ConversationID).
			SetPermanentURL(note.PermanentURL).
			SetIsPin(note.IsPin).
			SetIsReply(note.IsReply).
			SetIsRetweet(note.IsRetweet).
			SetRetweetedStatusID(note.RetweetedStatusID).
			SetPostAt(note.TimeParsed).
			SetReplyTo(note.InReplyToStatusID).
			SetSensitiveContent(note.SensitiveContent).
			SetLikes(note.Likes).
			SetViews(note.Views).
			SetRetweets(note.Retweets).
			SetReplies(note.Replies).
			SetUrls(note.URLs).
			SetHTMLText(note.HTML).
			SetHashTags(note.Hashtags)

		var photoIDList []string
		var photoURLList []string
		for _, photo := range note.Photos {
			photoIDList = append(photoIDList, photo.ID)
			photoURLList = append(photoURLList, photo.URL)
		}
		noteCreator.SetPhotoIds(photoIDList).
			SetPhotoUrls(photoURLList)

		var videoIDList []string
		var videoPreviewList []string
		var videoURLList []string
		for _, video := range note.Videos {
			videoIDList = append(videoIDList, video.ID)
			videoURLList = append(videoURLList, video.URL)
			videoPreviewList = append(videoPreviewList, video.URL)
		}
		// 暂时把 gif和video都存放到一起
		for _, gif := range note.GIFs {
			videoIDList = append(videoIDList, gif.ID)
			videoURLList = append(videoURLList, gif.URL)
			videoPreviewList = append(videoPreviewList, gif.URL)
		}
		noteCreator.SetVideoID(videoIDList).
			SetVideoPreview(videoPreviewList).
			SetVideoUrls(videoURLList)

		var mentionID []string
		var mentionName []string
		var mentionUserName []string
		for _, mention := range note.Mentions {
			mentionID = append(mentionID, mention.ID)
			mentionName = append(mentionName, mention.Name)
			mentionUserName = append(mentionUserName, mention.Username)
		}
		noteCreator.SetMentionID(mentionID).
			SetMentionName(mentionName).
			SetMentionUsername(mentionUserName)

		err = noteCreator.OnConflictColumns(twitternote.FieldID).
			UpdateNewValues().
			Update(func(upsert *core.TwitterNoteUpsert) {
				//upsert.ClearFetchedAt()
				upsert.SetIgnore(twitternote.FieldFetchedAt)
			}).
			Exec(ctx)
		if err != nil {
			break
		}

		minSleep := 300
		maxSleep := 1000
		sleepTime := rand.Intn(maxSleep-minSleep+1) + minSleep
		time.Sleep(time.Millisecond * time.Duration(sleepTime))
	}

	newNoteList, err := dbClient.TwitterNote.Query().
		Where(twitternote.IDIn(thisFetchedNoteIDList...),
			twitternote.FetchedAtEQ(fetchedTime)).
		All(context.Background())
	if err != nil {
		return nil, err
	}
	newCount := len(newNoteList)

	log.Info().
		Int("new note count", newCount).
		Msg("fetch notes done")

	err = dbClient.TwitterNotesFetchHistory.Create().
		SetFetchedAt(fetchedTime).
		SetUserID(twtProfile.UserID).
		SetUsername(twtProfile.UserName).
		SetName(twtProfile.Name).
		SetFetchCount(fetchedCount).
		SetNewCount(newCount).
		Exec(context.Background())
	if err != nil {
		log.Err(err).Msg("save notes fetch history failed")
	}
	return newNoteList, nil
}
