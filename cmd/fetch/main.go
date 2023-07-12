package main

import (
	"context"
	"encoding/hex"
	"entgo.io/ent/dialect/sql"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/eve"
	"freefrom.space/nobot/eve/event"
	"freefrom.space/nobot/eve/migrate"
	"freefrom.space/nobot/eve/relay"
	"github.com/joeshaw/envdecode"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"github.com/samber/lo"
	"gopkg.in/yaml.v2"
	"os/signal"
	"syscall"

	"os"
	"strings"
	"sync"
	"time"
	"unsafe"
)

type (
	Config struct {
		AppMode string `env:"APP_MODE,default=dev"`
		Verbose bool   `env:"VERBOSE,default=false"`
		DbURL   string `env:"DB_URL,default=postgresql://postgres:postgres@127.0.0.1:5432/postgres?search_path=eve&connect_timeout=3"`
	}
)

var (
	neverAgain   sync.Once
	globalConfig Config
)

func GlobalConfig() *Config {
	neverAgain.Do(func() {
		config := &globalConfig
		err := envdecode.Decode(config)
		if err != nil {
			log.Fatal().Err(err).Msg("load config failed")
		}

		// dev模式使用从环境变量中读取的值
		// 其他模式就使用预定义的服务器URL了
		if config.AppMode == "dev" {
		} else if config.AppMode == "local" {
		} else if config.AppMode == "stg" {
			config.DbURL = "postgresql://postgres:postgres@db.ccjehbluyfnt.ap-northeast-1.rds.amazonaws.com:5432/postgres?search_path=eve&connect_timeout=3"
		} else if config.AppMode == "prod" {
			config.DbURL = "postgresql://postgres:postgres@db.ccjehbluyfnt.ap-northeast-1.rds.amazonaws.com:5432/postgres?search_path=eve&connect_timeout=3"
		} else {
			log.Fatal().Msg("unknown app mode")
		}

		log.Info().
			Str("app mode", config.AppMode).
			Msg("config load ok")

	})
	return &globalConfig
}

type (
	Relays struct {
		Relays []string `yaml:"relays"`
	}
)

func importRelays(client *eve.Client) error {
	relays := Relays{}
	fileContent, err := os.ReadFile("data/relays.yaml")
	if err != nil {
		return err
	}
	err = yaml.Unmarshal(fileContent, &relays)
	if err != nil {
		return err
	}
	err = client.Relay.CreateBulk(
		lo.Map(relays.Relays, func(item string, index int) *eve.RelayCreate {
			return client.Relay.Create().SetURL(item).SetEnable(true)
		})...,
	).
		OnConflictColumns(relay.FieldURL).
		UpdateNewValues().
		Exec(context.Background())

	return err
}

var (
	nostrBandTopRelay = []string{
		"wss://freerelay.xyz",
		"wss://relay.nostr.band",
		"wss://relay.damus.io",
		"wss://atlas.nostr.land",
		"wss://brb.io",
		"wss://eden.nostr.land",
		"wss://no.str.cr",
		"wss://nos.lol",
		"wss://nostr-pub.semisol.dev",
		"wss://nostr-pub.wellorder.net",
		"wss://nostr-relay.wlvs.space",
		"wss://nostr.bitcoiner.social",
		"wss://nostr.fmt.wiz.biz",
		"wss://nostr.inosta.cc",
		"wss://nostr.milou.lol",
		"wss://nostr.mom",
		"wss://nostr.onsats.org",
		"wss://nostr.orangepill.dev",
		"wss://nostr.oxtr.dev",
		"wss://nostr.rocks",
		"wss://nostr.sandwich.farm",
		"wss://nostr.wine",
		"wss://nostr.zebedee.cloud",
		"wss://offchain.pub",
		"wss://puravida.nostr.land",
		"wss://relay.current.fyi",
		"wss://relay.nostr.bg",
		"wss://relay.nostr.ch",
		"wss://relay.nostr.com.au",
		"wss://relay.nostr.info",
		"wss://relay.nostrati.com",
		"wss://relay.orangepill.dev",
		"wss://relay.snort.social",
	}
)

func main() {
	ConfigZeroLog()
	config := GlobalConfig()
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
		log.Fatal().Err(err).
			Str("db", config.DbURL).
			Msg("Create/migrate db schema failed.")
	}
	//if err := importRelays(entClient.Debug()); err != nil {
	//	log.Err(err).Msg("import relays failed")
	//}

	ctx := context.Background()

	enabledRelays, err := entClient.Relay.Query().Where(relay.EnableEQ(true)).
		Limit(2).
		Order(relay.ByID(sql.OrderAsc())).
		All(ctx)
	if err != nil {
		log.Err(err).Msg("query relay failed")
		return
	}

	relayList := lo.Map(enabledRelays, func(relay *eve.Relay, index int) string {
		return relay.URL
	})
	if true {
		relayList = nostrBandTopRelay[:2]
	}

	relayPool := nostr.NewSimplePool(ctx)
	go fetchEvents(relayPool, relayList, entClient)

	var gracefulShutdown = make(chan os.Signal, 1)
	signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
	<-gracefulShutdown
}

func fetchEvents(relayPool *nostr.SimplePool, relayList []string, entClient *eve.Client) {

	year, month, day := 2023, time.July, 10
	startDate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
	startOfToday := time.Now().UTC().Truncate(time.Hour * 24)

	for ts := startDate; ts.Before(startOfToday); ts = ts.Add(time.Hour * 24) {
		fetchEventByDay(relayPool, relayList, entClient,
			[]int{nostr.KindSetMetadata,
				nostr.KindTextNote,
				nostr.KindRecommendServer,
				nostr.KindContactList,
				nostr.KindEncryptedDirectMessage,
				nostr.KindDeletion,
				nostr.KindRepost,
				nostr.KindReaction,
			},
			ts)
		time.Sleep(time.Second * 3)
	}
	log.Info().Msg("fetch finished")
}

func saveEvent(ctx context.Context, ev *nostr.Event, client *eve.Client) {
	pubkey, err := hex.DecodeString(ev.PubKey)
	if err != nil {
		return
	}
	id, err := hex.DecodeString(ev.ID)
	if err != nil {
		return
	}
	sig, err := hex.DecodeString(ev.Sig)
	if err != nil {
		return
	}
	err = client.Event.Create().
		SetPubkey(pubkey).
		SetEventID(id).
		SetKind(int64(ev.Kind)).
		SetCreatedAt(ev.CreatedAt.Time()).
		SetContent(ev.Content).
		SetTags(*(*[][]string)(unsafe.Pointer(&ev.Tags))).
		SetSig(sig).
		OnConflictColumns(event.FieldEventID).
		Ignore().
		Exec(ctx)
	if err != nil {
		log.Err(err).Msg("save newEvent to db failed")
	}
}

func fetchEventByDay(relayPool *nostr.SimplePool, relayList []string, entClient *eve.Client,
	kinds []int,
	day time.Time,
) {
	ctx := context.Background()
	until := day.Add(time.Hour * 24)
	pubkeyMetaDataFilter := nostr.Filters{
		nostr.Filter{
			Kinds: kinds,
			Since: lo.ToPtr(nostr.Timestamp(day.Unix())),
			Until: lo.ToPtr(nostr.Timestamp(until.Unix())),
		},
	}
	log.Info().
		Time("since", day).
		Time("until", until).
		Ints("kinds", kinds).
		Msg("fetch event")

	eventChan := relayPool.SubManyEose(ctx, relayList, pubkeyMetaDataFilter)
	for newEvent := range eventChan {
		saveEvent(ctx, newEvent, entClient)
	}
	log.Info().Msg("fetch event by day ok")
}

func ConfigZeroLog() {
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimestampFieldName = strings.ToLower("timestamp")
	zerolog.TimeFieldFormat = time.RFC3339Nano
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339Nano})
}
