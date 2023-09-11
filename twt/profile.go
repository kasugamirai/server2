package twt

import (
	"context"
	"encoding/json"
	"errors"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/twitterprofile"
	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip19"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"time"
)

var UpsertProfileCmd = &cli.Command{
	Name:    "profile-upsert",
	Aliases: []string{"pu"},
	Usage:   "从推特获取profile到本地并保存",
	Flags: []cli.Flag{
		&cli.StringSliceFlag{
			Name:    "username",
			Aliases: []string{"u"},
			//Required: true,
			Usage: "twitter user name, 可以重复设置,一次获取多位用户的profile",
		},
		DbFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		// open db
		dataFile := cliCtx.String("db")
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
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
		for _, userName := range userNameList {
			if err := FetchProfileToLocal(dbClient, scraper, userName); err != nil {
				log.Err(err).
					Str("username", userName).
					Msg("upsert profile failed")
			}
			time.Sleep(time.Second * 1)
		}
		return nil
	},
}

var ProfileUpdateCmd = &cli.Command{
	Name:    "profile-update",
	Aliases: []string{"pu"},
	Usage:   "对已经获取到本地的profile 创建 nostr key, 或更新profile event到relay",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:    "cmd",
			Aliases: []string{"c"},
			Usage: `
create-nostr: create keys
update-profile: update current profile and publish to relays
`,
		},
		DbFlag,
		RelayFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		// open db
		dataFile := cliCtx.String("db")
		relayList := cliCtx.StringSlice("relay")

		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)
		ctx := context.Background()

		cmd := cliCtx.String("cmd")
		switch cmd {
		default:
			log.Info().Str("cmd", cmd).Msg("unknown cmd")
		case "update-profile":

			log.Info().Msg("create nostr profile")

			pq := dbClient.TwitterProfile.Query().
				Where(twitterprofile.NsecKeyNotNil(),
					twitterprofile.PublishNostrEQ(true),
				)

			profileList, err := pq.
				All(ctx)
			if err != nil {
				return err
			}
			for _, profile := range profileList {
				log.Info().
					Str("display name", profile.Name).
					Str("user name", profile.UserName).
					Msg("create nostr profile")

				metadataJsonStr, _ := json.Marshal(Metadata{
					Name:        profile.Name,
					DisplayName: profile.Name,
					UserName:    profile.UserName,
					Website:     profile.Website,
					Picture:     profile.Avatar,
					Banner:      profile.Banner,
					About:       profile.Biography,
					NIP05:       "",
					LUD16:       "",
					Location:    profile.Location,
					Src:         profile.URL,
				})

				metaEvent := &nostr.Event{
					CreatedAt: nostr.Now(),
					Kind:      nostr.KindSetMetadata,
					Tags:      make(nostr.Tags, 0),
					Content:   string(metadataJsonStr),
				}
				_ = metaEvent.Sign(profile.PrivateKeyHex)

				relayPool := nostr.NewSimplePool(context.Background())
				status, err := PublishSignedEventToRelay(context.Background(),
					relayPool, relayList, metaEvent)
				if err != nil {
					log.Err(err).Msg("update profile failed")
				} else {
					log.Info().
						Bool("publish at lease one", status).
						Str("event", metaEvent.String()).
						Msg("update profile to relay ok")
				}
				CloseRelayPool(relayPool)
			}
		case "create-nostr":
			log.Info().Msg("create nostr keys for twitter profiles")

			pq := dbClient.TwitterProfile.Query().
				Where(twitterprofile.NsecKeyIsNil())

			profileList, err := pq.
				All(ctx)
			if err != nil {
				return err
			}
			for _, profile := range profileList {
				log.Info().
					Str("display name", profile.Name).
					Str("user name", profile.UserName).
					Msg("profile nostr keys missing")

				secKeyHex := nostr.GeneratePrivateKey()
				secKeyNIP19, _ := nip19.EncodePrivateKey(secKeyHex)
				pubKeyHex, _ := nostr.GetPublicKey(secKeyHex)
				pubKeyNIP19, _ := nip19.EncodePublicKey(pubKeyHex)
				err = dbClient.TwitterProfile.UpdateOne(profile).
					SetNsecKey(secKeyNIP19).
					SetNpubKey(pubKeyNIP19).
					SetPrivateKeyHex(secKeyHex).
					SetPublicKeyHex(pubKeyHex).
					SetPublishNostr(false).
					Exec(ctx)
				if err != nil {
					log.Err(err).Msg("update profile failed")
				}
			}
		}

		return nil
	},
}

type RelayStatus struct {
	RelayURL string
	Status   string
}

var (
	ErrorTargetRelayListEmpty = errors.New("target relay list empty")
)

// PublishSignedEventToRelay 参数错误返回error, 所有relay全部发送失败返回false, 至少有一个发布成功就返回true
func PublishSignedEventToRelay(ctx context.Context,
	relayPool *nostr.SimplePool,
	relayURLList []string, event *nostr.Event,
) (bool, error) {
	total := len(relayURLList)
	if total == 0 {
		return false, ErrorTargetRelayListEmpty
	}
	okCount := 0
	failedCount := 0
	for _, relayURL := range relayURLList {
		relay, err := relayPool.EnsureRelay(relayURL)
		if err != nil {
			log.Err(err).
				Str("relay", relayURL).
				Msg("relay ensure connection failed")
			failedCount += 1
			continue
		}
		if status, err := relay.Publish(ctx, *event); err != nil {
			log.Err(err).
				Str("relay", relayURL).
				Msg("relay publish failed")
			failedCount += 1
		} else {
			if status == nostr.PublishStatusSent || status == nostr.PublishStatusSucceeded {
				okCount += 1
			} else {
				failedCount += 1
			}
		}
	}
	return okCount > 0, nil
}

func CloseRelayPool(relayPool *nostr.SimplePool) {
	for _, relay := range relayPool.Relays {
		if relay.IsConnected() {
			_ = relay.Close()
		}
	}
}

type Metadata struct {
	Name        string `json:"name,omitempty"`
	About       string `json:"about,omitempty"`
	Picture     string `json:"picture,omitempty"`
	NIP05       string `json:"nip05,omitempty"`
	Banner      string `json:"banner,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
	LUD16       string `json:"lud16,omitempty"`
	UserName    string `json:"username,omitempty"`
	Website     string `json:"website,omitempty"`
	Location    string `json:"location,omitempty"`
	Src         string `json:"src,omitempty"`
	IsBot       bool   `json:"is_bot,omitempty"`
}

var ProfileListCmd = &cli.Command{
	Name:    "profile-list",
	Aliases: []string{"pl"},
	Usage:   "list local profiles",
	Flags: []cli.Flag{
		&cli.BoolFlag{
			Name:    "all",
			Aliases: []string{"a"},
			Usage:   "show all profiles, default only show active profiles",
		},
		DbFlag,
	},
	Action: func(cliCtx *cli.Context) error {
		// open db
		dataFile := cliCtx.String("db")
		dbClient, err := core.Open(sqliteDriver, SqliteDataSourceByFile(dataFile))
		if err != nil {
			return err
		}
		defer func(client *core.Client) {
			_ = client.Close()
		}(dbClient)
		ctx := context.Background()

		showAll := cliCtx.Bool("all")

		pq := dbClient.TwitterProfile.Query()

		if !showAll {
			pq.Where(twitterprofile.ActiveEQ(true))
		}

		profileList, err := pq.
			All(ctx)
		if err != nil {
			return err
		}
		for _, profile := range profileList {
			log.Info().
				Str("display name", profile.Name).
				Str("user name", profile.UserName).
				Int("profile note count", profile.TwitterCount).
				Int("followers count", profile.FollowersCount).
				Bool("active (是否启用推文自动更新)?", profile.Active).
				Msg("profile")
		}

		return nil
	},
}
