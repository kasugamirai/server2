package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"time"

	html2md "github.com/JohannesKaufmann/html-to-markdown"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/renderer"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"freefrom.space/nobot/api"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/cmd/server"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/core/migrate"
	"freefrom.space/nobot/core/rsssource"
	"freefrom.space/nobot/mtt"
)

var rootCmd = &cobra.Command{
	Use: "nobot",
	Long: `nobot-express, 从外部源如RSS,SNS账号等来源同步内容到nostr网络.

功能(目标):

1. manage rss source list
2. fetch notes from configured source
3. manage nostr relays & keys
4. publish to nostr

To run, use:

- 'nobot rss update-source'
- 'nobot rss fetch'

`,
	Example: `  $ nobot rss fetch
  $ nobot rss update-source
`,

	SilenceUsage: true,
}

const fullDocsFooter = `nostr for Free From 1984`

func init() {
	// 给默认的帮助模板加上 参考链接footer
	rootCmd.SetHelpTemplate(rootCmd.HelpTemplate() + "\n" + fullDocsFooter + "\n")

	RegisterCommand(Command{
		Name:  "rss",
		Func:  cmdRSS,
		Short: "rss related",
	})
	RegisterCommand(Command{
		Name:  "run",
		Func:  cmdRun,
		Short: "run",
	})
	RegisterCommand(Command{
		Name:  "dev",
		Func:  cmdDev,
		Short: "dev",
	})
	RegisterCommand(Command{
		Name:  "pandoc",
		Func:  cmdPandoc,
		Short: "document format convert",
	})
	RegisterCommand(Command{
		Name:  "source",
		Short: "update rss source with meta info",
		Func: func(f Flags) (int, error) {
			config := base.GlobalConfig()

			entDrive, _ := base.OpenEntClientWithPGX(config.Config().DbURL)
			entClient := core.NewClient(core.Driver(entDrive))
			defer entClient.Close()

			ctx := context.Background()

			targetSourceList, err := entClient.RssSource.Query().
				Where(
					// rsssource.URLHasPrefix("https://www.scmp.com/rss/"),
					rsssource.DescIsNil(),
					// rsssource.NameEQ(""),
				).
				All(ctx)
			if err != nil {
				return -1, err
			}
			log.Info().
				Int("target source count", len(targetSourceList)).
				Msg("目标源[名字为空🈳️] query ok, 获取并设置基础信息")

			feedParser := api.AppFeedParser()

			for _, targetRssSource := range targetSourceList {
				feed, err := feedParser.ParseURL(targetRssSource.URL)
				if err != nil {
					log.Err(err).
						Str("name", targetRssSource.Name).
						Str("url", targetRssSource.URL).
						Msg("fetch feed failed")
					continue
				}
				err = entClient.RssSource.UpdateOne(targetRssSource).
					SetName(feed.Title).
					SetDesc(feed.Description).
					SetLang(feed.Language).
					Exec(ctx)
				if err != nil {
					log.Err(err).
						Str("url", targetRssSource.URL).
						Msg("update source with fetch meta info failed")
					continue
				}
				log.Info().
					Str("feed link", feed.FeedLink).
					Str("feed link", targetRssSource.URL).
					Bool("url match?", feed.FeedLink == targetRssSource.URL).
					Msg("update rss source with fetched meta info ok")
			}

			return 0, nil
		},
	})
}

func caddyCmdToCobra(caddyCmd Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   caddyCmd.Name,
		Short: caddyCmd.Short,
		Long:  caddyCmd.Long,
		RunE: func(cmd *cobra.Command, _ []string) error {
			fls := cmd.Flags()
			_, err := caddyCmd.Func(Flags{fls})
			return err
		},
	}
	cmd.Flags().AddGoFlagSet(caddyCmd.Flags)
	return cmd
}

type Flags struct {
	*pflag.FlagSet
}

func (f Flags) String(name string) string {
	flag := f.FlagSet.Lookup(name)
	if flag != nil {
		return flag.Value.String()
	} else {
		return ""
	}
}

func (f Flags) Bool(name string) bool {
	val, _ := strconv.ParseBool(f.String(name))
	return val
}

func (f Flags) Int(name string) int {
	val, _ := strconv.ParseInt(f.String(name), 0, strconv.IntSize)
	return int(val)
}

func (f Flags) Float64(name string) float64 {
	val, _ := strconv.ParseFloat(f.String(name), 64)
	return val
}

func (f Flags) Duration(name string) time.Duration {
	val, _ := time.ParseDuration(f.String(name))
	return val
}

type CommandFunc func(Flags) (int, error)

// Commands returns a list of commands initialised by Register Command
func Commands() map[string]Command {
	return commands
}

var commands = map[string]Command{}

type Command struct {
	Name  string      // Required.
	Func  CommandFunc // Required.
	Short string      // Required.
	Long  string
	Usage string
	Flags *flag.FlagSet
}

func RegisterCommand(cmd Command) {
	if cmd.Name == "" {
		panic("command name is required")
	}
	if cmd.Func == nil {
		panic("command function missing")
	}
	if cmd.Short == "" {
		panic("command short string is required")
	}
	if _, exists := commands[cmd.Name]; exists {
		panic("command already registered: " + cmd.Name)
	}
	if !commandNameRegex.MatchString(cmd.Name) {
		panic("invalid command name")
	}
	rootCmd.AddCommand(caddyCmdToCobra(cmd))
}

var commandNameRegex = regexp.MustCompile(`^[a-z0-9]$|^([a-z0-9]+-?[a-z0-9]*)+[a-z0-9]$`)

func cmdRun(fl Flags) (int, error) {
	return 0, nil
}

func cmdDev(fl Flags) (int, error) {
	md := goldmark.New(
		goldmark.WithRendererOptions(
			renderer.WithNodeRenderers(util.Prioritized(mtt.NewPlainTextRenderer(), 0)),
		),
	)

	markdown := []byte(mtt.MdTest)

	fmt.Println(string(markdown))
	fmt.Println()

	var buf1 bytes.Buffer
	if err := goldmark.Convert(markdown, &buf1); err != nil {
		fmt.Println("Failed to convert Markdown:", err)
		return 0, nil
	}
	fmt.Println(buf1.String())

	doc := md.Parser().Parse(text.NewReader(markdown))
	doc.Dump(markdown, 0)

	var buf bytes.Buffer
	if err := md.Convert(markdown, &buf); err != nil {
		fmt.Println("Failed to convert Markdown:", err)
		return 0, nil
	}
	fmt.Println(buf.String())

	return 0, nil
}

func cmdPandoc(fl Flags) (int, error) {
	file := fl.Arg(0)
	if file == "" {
		return 1, nil
	}
	html2md := html2md.NewConverter("", true, nil)
	fileContent, err := os.ReadFile(file)
	if err != nil {
		return 0, err
	}
	if mdCnt, err := html2md.ConvertBytes(fileContent); err == nil {
		// fmt.Println(string(mdCnt))
		// fmt.Println()
		fmt.Println(mtt.MarkdownToPlainText(string(mdCnt)))
	}

	return 0, nil
}

func main() {
	server.ConfigZeroLog()
	if len(os.Args) == 0 {
		log.Fatal().Msg("no arguments provided by OS; args[0] must be command")
	}
	if err := rootCmd.Execute(); err != nil {
		log.Fatal().Err(err).Msg("execute cmd failed")
	}
}

func cmdRSS(fl Flags) (int, error) {
	config := base.GlobalConfig()

	entDrive, db := base.OpenEntClientWithPGX(config.Config().DbURL)
	entClient := core.NewClient(core.Driver(entDrive))
	defer entClient.Close()

	// 创建/迁移db schema
	if fl.Bool("create_schema") {
		err := entClient.Schema.Create(context.Background(),
			migrate.WithGlobalUniqueID(true),
			migrate.WithDropIndex(true),
			migrate.WithDropColumn(true),
		)
		if err != nil {
			log.Fatal().Err(err).
				Str("db", config.Config().DbURL).
				Msg("Create/migrate db schema failed.")
		}
	}

	h, close := api.NewAppHandler(entClient, db)
	defer close()
	ctx := context.Background()

	arg := fl.Arg(0)
	switch arg {
	case "update-source":
		if err := h.UpdateRssSourceList(ctx); err != nil {
			log.Err(err).Msg("update rss source list failed")
		}
	case "fetch":
		if err := h.FetchNotes(ctx); err != nil {
			log.Err(err).Msg("fetch notes from rss source failed")
		}
	case "publish":
		if err := h.PublishToNoStr(ctx); err != nil {
			log.Err(err).Msg("publish notes to nostr relays failed")
		}
	case "create-policy":
		if err := h.CreatePublishPolicy(ctx); err != nil {
			log.Err(err).Msg("failed")
		}
	case "mirror-rss-keys":
		if err := h.MirrorRssKeys(ctx); err != nil {
			log.Err(err).Msg("failed")
		}
	case "create-keys":
		if err := h.GenerateKeys(ctx); err != nil {
			log.Err(err).Msg("generate keys failed")
		}
	case "update-relays":
		if err := h.UpdateRelays(ctx); err != nil {
			log.Err(err).Msg("update relays failed")
		}
	case "dev":
		if err := h.Dev(ctx); err != nil {
			log.Err(err).Msg("failed")
		}
	case "list":
		if err := h.ListPublishedNotes(ctx); err != nil {
			log.Err(err).Msg("failed")
		}
	case "follow":
		if err := h.SaveFollowingList(ctx); err != nil {
			log.Err(err).Msg("failed")
		}
	default:
		log.Info().Str("arg", arg).Msg("unknown arg for rss cmd")
	}
	return 0, nil
}
