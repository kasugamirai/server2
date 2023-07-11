package main

import (
	"context"
	"entgo.io/ent/dialect/sql"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/eve"
	"freefrom.space/nobot/eve/migrate"
	"freefrom.space/nobot/eve/relay"
	"github.com/joeshaw/envdecode"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
	"github.com/samber/lo"
	"gopkg.in/yaml.v2"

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

	botRelayPool := nostr.NewSimplePool(ctx)

	//since := time.Now().Add(-time.Second * 30)
	// since := time.Now().Add(-time.Hour * 1)
	pubkeyMetaDataFilter := nostr.Filters{
		nostr.Filter{
			Kinds: []int{nostr.KindSetMetadata},
		},
	}

	eventChan := botRelayPool.SubManyEose(ctx, relayList, pubkeyMetaDataFilter)
	for newEvent := range eventChan {
		err := entClient.Event.Create().
			SetPubkey(newEvent.PubKey).
			SetID(newEvent.ID).
			SetKind(int64(newEvent.Kind)).
			SetCreatedAt(newEvent.CreatedAt.Time()).
			SetContent(newEvent.Content).
			SetTags(*(*[][]string)(unsafe.Pointer(&newEvent.Tags))).
			//OnConflictColumns(event.FieldPubkey).
			//UpdateNewValues().
			Exec(ctx)
		if err != nil {
			log.Err(err).Msg("save newEvent to db failed")
		} else {
			log.Info().
				Msg("save newEvent ok")
		}
	}
}

func ConfigZeroLog() {
	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	zerolog.SetGlobalLevel(zerolog.DebugLevel)
	zerolog.TimestampFieldName = strings.ToLower("timestamp")
	zerolog.TimeFieldFormat = time.RFC3339Nano
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr, TimeFormat: time.RFC3339Nano})
}
