package main

import (
	"context"
	"encoding/hex"

	"freefrom.space/nobot/cmd/internal"

	"entgo.io/ent/dialect/sql"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/eve"
	"freefrom.space/nobot/eve/event"
	"freefrom.space/nobot/eve/migrate"
	"freefrom.space/nobot/eve/relay"
	"github.com/nbd-wtf/go-nostr"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"gopkg.in/yaml.v2"

	"os"
	"time"
	"unsafe"
)

type (
	Relays struct {
		Relays []string `yaml:"relays"`
	}
)

func ImportRelays(client *eve.Client) error {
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
		"wss://relay.damus.io",
		"wss://nos.lol",
		"wss://nostr-pub.semisol.dev",
		"wss://nostr-pub.wellorder.net",
		"wss://atlas.nostr.land",
		"wss://relay.nostr.band",
		"wss://brb.io",
		"wss://eden.nostr.land",
		"wss://no.str.cr",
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
		log.Fatal().Err(err).
			Str("db", config.DbURL).
			Msg("Create/migrate db schema failed.")
	}
	//if err := ImportRelays(entClient.Debug()); err != nil {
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
		relayList = nostrBandTopRelay[1:2]
	}

	relayPool := nostr.NewSimplePool(ctx)
	// go fetchEvents(relayPool, relayList, entClient)
	fetchEvents(relayPool, relayList, entClient)

	// var gracefulShutdown = make(chan os.Signal, 1)
	// signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)
	// <-gracefulShutdown
}

func fetchEvents(relayPool *nostr.SimplePool, relayList []string, entClient *eve.Client) {

	// startOfToday := time.Now().UTC().Truncate(time.Hour * 24)
	// startOfTomorrow := time.Now().
	// 	AddDate(0, 0, 1).
	// 	UTC().Truncate(time.Hour * 24)

	startDate := time.Date(
		2023, time.June, 1,
		0, 0, 0, 0, time.UTC)
	endDate := time.Date(
		2023, time.July, 1,
		0, 0, 0, 0, time.UTC)
	const spanMinutes = 2

	for ts := startDate; ts.Before(endDate); ts = ts.Add(time.Minute * spanMinutes) {
		until := ts.Add(time.Minute * spanMinutes)
		fetchEventByDay(relayPool, relayList, entClient,
			[]int{
				nostr.KindSetMetadata,
				nostr.KindTextNote,
				nostr.KindRecommendServer,
				nostr.KindContactList,
				// nostr.KindEncryptedDirectMessage,
				// nostr.KindDeletion,
				nostr.KindRepost,
				nostr.KindReaction,
				1984,
			},
			ts, until)
		time.Sleep(time.Second * 3)
	}
	log.Info().Msg("fetch histories finished")

	ts := time.Now().Add(-time.Minute * 3)
	for {
		until := time.Now()
		time.Sleep(time.Second * 60)
		fetchEventByDay(relayPool, relayList, entClient,
			[]int{
				nostr.KindSetMetadata,
				nostr.KindTextNote,
				nostr.KindRecommendServer,
				nostr.KindContactList,
				// // nostr.KindEncryptedDirectMessage,
				// // nostr.KindDeletion,
				nostr.KindRepost,
				nostr.KindReaction,
				1984,
			},
			ts, until)
		ts = until
	}
}

func fetchEventByDay(relayPool *nostr.SimplePool, relayList []string, entClient *eve.Client,
	kinds []int, sinceTime time.Time, until time.Time,
) {
	ctx := context.Background()
	pubkeyMetaDataFilter := nostr.Filters{
		nostr.Filter{
			Kinds: kinds,
			Since: lo.ToPtr(nostr.Timestamp(sinceTime.Unix())),
			Until: lo.ToPtr(nostr.Timestamp(until.Unix())),
			Limit: 1000,
		},
	}
	log.Info().
		Time("since", sinceTime).
		Time("until", until).
		Ints("kinds", kinds).
		Strs("relays", relayList).
		Msg("fetch and save events from relay list")

	currentCount, err := showNotesCount(ctx, kinds, entClient)
	if err != nil {
		log.Err(err).Msg("query count failed")
	}
	saveOkCount := 0
	for newEvent := range relayPool.SubManyEose(ctx, relayList, pubkeyMetaDataFilter) {
		if err := saveEvent(ctx, newEvent, entClient); err != nil {
			log.Err(err).Msg("save event to db failed")
		} else {
			saveOkCount += 1
		}
	}
	newCount, err := showNotesCount(ctx, kinds, entClient)
	if err != nil {
		log.Err(err).Msg("query count failed")
	}
	log.Info().
		Int("target event count", newCount).
		Int("new added event count", newCount-currentCount).
		Int("fetch & save ok count", saveOkCount).
		Msg("fetch event by time span ok")
}

func saveEvent(ctx context.Context, ev *nostr.Event, client *eve.Client) error {
	pubkey, err := hex.DecodeString(ev.PubKey)
	if err != nil {
		return err
	}
	id, err := hex.DecodeString(ev.ID)
	if err != nil {
		return err
	}
	sig, err := hex.DecodeString(ev.Sig)
	if err != nil {
		return err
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
		return err
	}
	return nil
}

func showNotesCount(ctx context.Context, kinds []int, client *eve.Client) (int, error) {
	c, err := client.Event.Query().
		Where(event.KindIn(lo.Map(kinds, func(i int, _ int) int64 { return int64(i) })...)).
		Count(ctx)
	if err != nil {
		return 0, err
	}
	return c, nil
}
