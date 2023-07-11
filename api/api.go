package api

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"github.com/carlmjohnson/requests"
	"github.com/nbd-wtf/go-nostr"
	"github.com/nbd-wtf/go-nostr/nip04"
	"github.com/nutsdb/nutsdb"
	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/renderer/html"

	"freefrom.space/nobot/core"
)

type AppHandler struct {
	Client *core.Client
	DB     *sql.DB
}

// NewAppHandler 生成项目的上下文
func NewAppHandler(client *core.Client, db *sql.DB) (*AppHandler, func()) {
	h := &AppHandler{
		Client: client,
		DB:     db,
	}
	return h, func() {
	}
}

type Query struct {
	Random func(int, int) int `egg:"(low=1,high=6)"`
}

var Q = Query{
	func(low, high int) int {
		log.Info().
			Int("low", low).
			Int("high", high).
			Msg("[query random] 5")

		return low + rand.Intn(high+1-low)
	},
}

func WithTx(ctx context.Context, client *core.Client, fn func(tx *core.Tx) error) error {
	tx, err := client.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return err
	}

	defer func() {
		if v := recover(); v != nil {
			tx.Rollback()
			panic(v)
		}
	}()

	if err := fn(tx); err != nil {
		if rerr := tx.Rollback(); rerr != nil {
			err = errors.Wrap(rerr, err.Error())
		}
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return nil
}

func TestSimpleMarkdownToPlainTxt() {
	var buf bytes.Buffer
	source := `
# 1 hello
![alt_txt](https://example.org/_demo_.jpg)

## h2

_love_ **and** *go*

### h3

1. abc
2. def

- dev
- go
`
	mdc := goldmark.New(
		goldmark.WithExtensions(extension.GFM),
		goldmark.WithParserOptions(
			parser.WithAutoHeadingID(),
		),
		goldmark.WithRendererOptions(
			html.WithHardWraps(),
			html.WithXHTML(),
		),
	)
	mdc.Convert([]byte(source), &buf)
	fmt.Print(buf.String())

	// fmt.Println()
	// fmt.Println(SimpleStripMarkdown(source))
}

func (h *AppHandler) Dev(ctx context.Context) error {
	TestSimpleMarkdownToPlainTxt()
	return nil
}

var (
	CurrentRelayPool *nostr.SimplePool
	BotStop          = false
)

func BotMain() {
	ctx := context.Background()

	botPubKeyHex, _ := nostr.GetPublicKey(botSecKeyHex)

	db, err := nutsdb.Open(
		nutsdb.DefaultOptions,
		nutsdb.WithDir("./nutsdb"),
	)
	if err != nil {
		log.Err(err).Send()
	}
	defer db.Close()

	err = db.View(func(tx *nutsdb.Tx) error {
		if e, err := tx.Get(defaultBucket, key_knownPubKeys); err == nil {
			decoder := gob.NewDecoder(bytes.NewReader(e.Value))
			if err := decoder.Decode(&knownPubKeys); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return
	}
	for k, _ := range knownPubKeys {
		log.Info().Str("pubkey", k).Msg("known user")
	}

	for {
		log.Info().
			Str("pubkey", botPubKeyHex).
			Strs("relay list", botRelayList).
			Msg("---> start to subscribe")

		since := time.Now().Add(-time.Second * 30)
		// since := time.Now().Add(-time.Hour * 1)
		filterList := nostr.Filters{
			nostr.Filter{
				Kinds: []int{
					nostr.KindEncryptedDirectMessage,
					// nostr.KindTextNote,
				},
				Since: lo.ToPtr(nostr.Timestamp(since.Unix())),
				Tags: nostr.TagMap{
					"p": []string{botPubKeyHex},
				},
			},
		}

		botRelayPool := nostr.NewSimplePool(context.Background())
		CurrentRelayPool = botRelayPool
		eventChan := botRelayPool.SubMany(ctx, botRelayList, filterList)

		// 这里不需要再检查relay状态了
		/*
			go func() {
				// note: 当前subMany返回时, ensure relay还没有结束, 所以这里还不能开始检查
				// 必须修改relay pool的实现, 等确认连接成功之后,才开始检查关闭.
				// 当前先这样work around
				time.Sleep(time.Second * 10)

				wg := sync.WaitGroup{}
				log.Trace().Msg("[relay conn error check] start relay pool error checking goroutine")
				for _, botRelay := range botRelayPool.Relays {
					wg.Add(1)
					go func(relay *nostr.Relay) {
						for {
							if relay.ConnectionError != nil {
								log.Trace().
									Err(relay.ConnectionError).
									Msg("[relay conn error check] error found, wait group done")
								wg.Done()
								return
							} else {
								time.Sleep(time.Second * 1)
							}
						}
					}(botRelay)
				}

				log.Trace().Msg("[relay conn error check] wait for all routine finished")
				wg.Wait()
				log.Trace().Msg("[relay conn error check] close event chan")
				// github.com/nbd-wtf/go-nostr@v0.18.12/pool.go:85
				// 本来就会close chan, 这里不能擅自关闭
				//close(eventChan)
			}()
		*/

		for event := range eventChan {
			go ProcessDMEvent(botRelayPool, db, event)
		}
		log.Info().Msg("<--- event chan finished")

		if BotStop {
			log.Info().Msg("bot stop set, returning")
			return
		}

		log.Info().Msg("sleep and then keep running")
		time.Sleep(time.Second * 5)
	}
}

func ProcessDMEvent(relayPool *nostr.SimplePool, db *nutsdb.DB, event *nostr.Event) {
	log.Info().
		Str("id", event.ID).
		Str("content", event.Content).
		Str("pubkey", event.PubKey).
		Int("kind", event.Kind).
		Str("created-at", event.CreatedAt.Time().Format(time.DateTime)).
		Msg("event")
	for _, tag := range event.Tags {
		log.Info().Strs("tag", tag).Send()
	}
	sharedSecret, err := nip04.ComputeSharedSecret(event.PubKey, botSecKeyHex)
	if err != nil {
		log.Err(err).Msg("Error computing shared key")
		return
	}
	plainMsg, err := nip04.Decrypt(event.Content, sharedSecret)
	if err != nil {
		log.Err(err).Msg("decrypt encrypted direct msg failed")
		return
	}
	// TODO 按顺序持久化到db中, 然后可以按账号处理
	if reply, err := DispatchCMD(db, event.PubKey, plainMsg); err != nil {
		log.Err(err).Msg("dispatch bot msg failed")
	} else {
		emsg, err := nip04.Encrypt(reply, sharedSecret)
		if err != nil {
			log.Err(err).Msg("encrypt direct msg failed")
			return
		}

		replyMsgEvent := &nostr.Event{
			CreatedAt: nostr.Now(),
			Kind:      nostr.KindEncryptedDirectMessage,
			Tags: nostr.Tags{
				nostr.Tag{"p", event.PubKey},
			},
			Content: emsg,
		}
		if err := replyMsgEvent.Sign(botSecKeyHex); err != nil {
			log.Err(err).Msg("sign event failed")
			return
		}
		// TODO 需要发布到relay pool的接口, 并有高级选项可以指定发送到哪些relay, 更新发送状态
		for _, relay := range relayPool.Relays {
			r, err := relay.Publish(context.Background(), *replyMsgEvent)
			if err != nil {
				log.Err(err).
					Str("relay", relay.URL).
					Msg("publish to relay failed.")
			} else {
				log.Info().
					Str("status", r.String()).
					Str("relay", relay.URL).
					Msg("publish reply ok")
			}
		}

	}
}

var (
	knownPubKeys map[string]bool = map[string]bool{
		"0c5f44dcf6fbd09b4b68a1ccbd9892c2982309946e6f988cefe36865cd413465": true,
	}
	defaultBucket    = "default"
	key_knownPubKeys = []byte("knownPubKeys")

	//baseURL = "http://localhost:4433"
	baseURL = "https://api.freefrom.space"

	botRelayList = []string{
		"wss://freerelay.xyz",
		"wss://relay.damus.io",
	}
	// 飞翔的海鸥
	// botSecKey    = "nsec1magen8ckn0zg090kfennhcdc2h0lgcxzakykcvqvd47kvfe3t3kq6sgtmx"
	botSecKeyHex = "df51999f169bc48795f64e673be1b855dff460c2ed896c300c6d7d6627315c6c"
)

type (
	Account struct {
		Name   string `json:"name"`
		Npub   string `json:"npub"`
		Pubkey string `json:"pubkey"`
	}
	ListResult struct {
		Data    []Account `json:"data"`
		Code    int       `json:"code"`
		Message string    `json:"message"`
	}
	DataBoolResult struct {
		Data    int    `json:"data"`
		Code    bool   `json:"code"`
		Message string `json:"message"`
	}
	DataIntResult struct {
		Data    int    `json:"data"`
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
)

func DispatchCMD(db *nutsdb.DB, senderPubKeyHex string, message string) (string, error) {
	args := strings.Split(message, " ")
	log.Debug().
		Int("le", len(args)).
		Strs("r", args).
		Msg("cmd")

	if len(args) < 1 {
		return "bad command", nil
	}

	cmd := args[0]
	switch cmd {
	case "list", "l":
		var httpRes ListResult
		err := requests.URL(baseURL + "/recommend/blacklist").
			ToJSON(&httpRes).
			Fetch(context.Background())
		if err != nil {
			return err.Error(), err
		}
		res, _ := json.MarshalIndent(httpRes, "", "  ")
		return "list ok\n" + string(res), nil

	case "add", "a":
		if len(args) < 2 {
			return "not enough args", nil
		}
		arg := args[1]
		if len(arg) != 63 || arg[0:4] != "npub" {
			return "bad npub key format", nil
		}
		knownPubKeys[arg] = true

		err := db.Update(func(tx *nutsdb.Tx) error {
			var buf bytes.Buffer
			enc := gob.NewEncoder(&buf)
			if err := enc.Encode(knownPubKeys); err != nil {
				return err
			}

			return tx.Put(defaultBucket, key_knownPubKeys, buf.Bytes(), 0)
		})

		return "new admin added: " + arg, err

	case "check", "c":
		if len(args) < 2 {
			return "not enough args", nil
		}
		arg := args[1]
		if len(arg) != 63 || arg[0:4] != "npub" {
			return "bad npub key format", nil
		}
		var httpRes ListResult
		err := requests.URL(baseURL + "/recommend/blacklist").
			ToJSON(&httpRes).
			Fetch(context.Background())
		if err != nil {
			return err.Error(), err
		}

		for _, v := range httpRes.Data {
			if v.Npub == arg {
				return "your key " + arg + " found in current block list", nil
			}
		}
		return "key " + arg + " not found in block list", nil

	case "block", "b":
		if len(args) < 2 {
			return "not enough args", nil
		}
		var keyList []string = []string{
			args[1],
		}
		for _, v := range keyList {
			if len(v) != 63 || v[0:4] != "npub" {
				return "bad npub key format", nil
			}
		}

		// var httpRes DataBoolResult
		var httpRes string
		err := requests.URL(baseURL + "/recommend/blacklist").
			BodyJSON(keyList).
			Post().
			ToString(&httpRes).
			Fetch(context.Background())
		if err != nil {
			return err.Error(), err
		}
		// res, _ := json.MarshalIndent(httpRes, "", "  ")
		// return "block ok\n" + string(res), nil
		return "block ok\n" + httpRes, nil

	case "unblock", "u":
		if len(args) < 2 {
			return "not enough args", nil
		}
		var keyList []string = []string{
			args[1],
		}
		for _, v := range keyList {
			if len(v) != 63 || v[0:4] != "npub" {
				return "bad npub key format", nil
			}
		}

		// var httpRes DataIntResult
		var httpRes string
		err := requests.URL(baseURL + "/recommend/blacklist").
			BodyJSON(keyList).
			Delete().
			ToString(&httpRes).
			Fetch(context.Background())
		if err != nil {
			return err.Error(), err
		}
		// res, _ := json.MarshalIndent(httpRes, "", "  ")
		// return "unblock ok\n" + string(res), nil
		return "unblock ok\n" + httpRes, nil
	case "help", "h", "?":
		return `help:
npub key校验: 只做了长度63,npub开头

添加用户至黑名单
block npub14xu4ykvj5jr2594nc8fln5mqf09q3u7ptdcj6ur3rwdwekxrm3zq86428l
b npub14xu4ykvj5jr2594nc8fln5mqf09q3u7ptdcj6ur3rwdwekxrm3zq86428l

从黑名单移除用户
unblock npub14xu4ykvj5jr2594nc8fln5mqf09q3u7ptdcj6ur3rwdwekxrm3zq86428l
u npub14xu4ykvj5jr2594nc8fln5mqf09q3u7ptdcj6ur3rwdwekxrm3zq86428l


查看黑名单用户
list

查看黑名单用户中是否包含
check[c] npub14xu4ykvj5jr2594nc8fln5mqf09q3u7ptdcj6ur3rwdwekxrm3zq86428l

help
`, nil
	default:
		return "unknown command: " + cmd, nil
	}
}
