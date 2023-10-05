package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog"
	"github.com/lxzan/gws"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/urfave/cli/v2"

	"freefrom.space/nobot/base"
	og "freefrom.space/nobot/ogent"
	ogent "freefrom.space/nobot/ogent/room"
	"freefrom.space/nobot/room"
	"freefrom.space/nobot/room/migrate"
)

func CommonIndex() http.HandlerFunc {
	count := 0
	return func(w http.ResponseWriter, r *http.Request) {
		count += 1
		w.WriteHeader(200)
		_, _ = fmt.Fprintf(w, "ok. %d", count)
	}
}

var verboseCount int

var Api = &cli.Command{
	Name:  "api",
	Usage: "starting a http API",
	Flags: []cli.Flag{
		&cli.IntFlag{
			Name:     "port",
			Category: "network",
			Usage:    "port to listen",
			Value:    8050,
			Required: false,
			Aliases:  []string{"p"},
		},
		&cli.StringFlag{
			Name:     "api_prefix",
			Category: "api",
			Value:    "chat",
			Usage:    "prefix for open api, must be an identifier(alpha num _)",
			Required: false,
			Aliases:  []string{"ap"},
			Action: func(c *cli.Context, s string) error {
				argPattern := `^[a-zA-Z0-9_]+$`
				re := regexp.MustCompile(argPattern)
				if re.MatchString(s) {
					return nil
				} else {
					return errors.New("api prefix must be an identifier(a-z 0-9 _)")
				}
			},
		},

		&cli.StringFlag{
			Name:     "db_url",
			Category: "db",
			Usage:    "postgres connection string",
			Required: false,
			Value:    "postgresql://postgres:postgres@127.0.0.1:5432/postgres?search_path=chat&connect_timeout=3",
			Aliases:  []string{"d"},
		},
		&cli.BoolFlag{
			Name:     "migrate",
			Usage:    "db schema auto migration",
			Category: "db",
			Aliases:  []string{"m"},
			Value:    false,
		},

		&cli.BoolFlag{
			Name:     "verbose",
			Usage:    "enable verbose log output. default: Warn, Info Debug Trace",
			Category: "misc",
			Aliases:  []string{"v"},
			Count:    &verboseCount,
			Action: func(c *cli.Context, b bool) error {
				if verboseCount > 3 {
					return errors.New("verbose count > 3")
				}
				return nil
			},
		},

		&cli.StringFlag{
			Name:        "mode",
			DefaultText: "dev",
			Category:    "misc",
			Usage:       "app mode: dev/stg/prod",
			Action: func(c *cli.Context, s string) error {
				if lo.Contains([]string{"dev", "stg", "prod"}, s) {
					return nil
				}
				return fmt.Errorf("app mode should be one of dev/stg/prod, but %s found", s)
			},
		},
	},
	Action: func(cliCtx *cli.Context) error {
		config := Config{
			AppMode:   cliCtx.String("mode"),
			Verbose:   verboseCount > 0,
			DbURL:     cliCtx.String("db_url"),
			DbMigrate: cliCtx.Bool("migrate"),
			Port:      cliCtx.Int("port"),
			ApiPrefix: cliCtx.String("api_prefix"),
		}
		logLevel := zerolog.WarnLevel
		if config.AppMode == "dev" {
			logLevel = zerolog.DebugLevel
		}
		switch verboseCount {
		case 1:
			logLevel = zerolog.InfoLevel
		case 2:
			logLevel = zerolog.DebugLevel
		case 3:
			logLevel = zerolog.TraceLevel
		}
		log.Logger = log.Level(logLevel)
		config.LogLevel = logLevel

		entDrive, db := base.OpenEntClientWithPGX(config.DbURL)
		entClient := room.NewClient(room.Driver(entDrive))
		defer func() { _ = entClient.Close() }()

		// 创建/迁移db schema
		if config.DbMigrate {
			log.Info().Msg("begin db migrate")
			err := entClient.Schema.Create(context.Background(),
				migrate.WithGlobalUniqueID(true),
				migrate.WithDropIndex(true),
				migrate.WithDropColumn(true),
			)

			if err != nil {
				log.Fatal().Err(err).
					Str("db", config.DbURL).
					Msg("Create/migrate db schema failed.")
			} else {
				log.Info().Msg("db migrate done")
				return nil
			}
		}

		if config.AppMode == "dev" {
			entClient = entClient.Debug() // 开启 DB的调试模式
		}
		apiHandler := &OgentHandler{
			Config:   config,
			DbClient: entClient,
			DB:       db,
		}
		ash := &AppSecurityHandler{}
		ogentServer, err := ogent.NewServer(
			apiHandler,
			ash,
			ogent.WithMaxMultipartMemory(32<<20), // 32 MB
		)
		if err != nil {
			log.Fatal().Err(err).
				Msg("New ogent server failed.")
		}

		logger := httplog.NewLogger("vu")

		rootRouter := chi.NewRouter()
		rootRouter.Use(cors.AllowAll().Handler)
		rootRouter.Get("/", CommonIndex())
		rootRouter.Group(func(openAPIRouter chi.Router) {
			openAPIRouter.Use(httplog.RequestLogger(logger))
			openAPIRouter.Use(middleware.PathRewrite("/"+config.ApiPrefix+"/", "/"))
			openAPIRouter.Handle("/"+config.ApiPrefix+"/*", ogentServer)
		})
		rootRouter.Handle("/ws", http.HandlerFunc(ws2))
		og.AddSwaggerUI(rootRouter)

		listenAddr := fmt.Sprintf("0.0.0.0:%d", config.Port)
		server := &http.Server{Addr: listenAddr, Handler: rootRouter}
		sc := make(chan error)
		go func() {
			log.Info().Str("Addr", listenAddr).Msg("Listen and Serve.")
			sc <- server.ListenAndServe()
		}()

		var gracefulShutdown = make(chan os.Signal, 1)
		signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)

		select {
		case serverDone := <-sc:
			log.Info().Err(serverDone).Msg("Server stopped.")
		case quitting := <-gracefulShutdown:
			log.Info().Str("received signal", quitting.String()).Msg("Shutdown server.")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
			defer cancel()
			_ = server.Shutdown(shutdownCtx)
			log.Info().Msg("Server shutdown ok.")
		}
		return nil
	},
}

func ws2(writer http.ResponseWriter, request *http.Request) {
	// 检查签名, 通过后完成upgrade

	// 检查主叫是否已经创建过房间, 是否已经是被叫
	// 检查被叫的状态是否ok, 全部ok之后,才能建立房间, 升级到ws协议
	socket, err := upgrader.Upgrade(writer, request)
	if err != nil {
		return
	}

	go func() {
		// Blocking prevents the context from being GC.
		socket.ReadLoop()
	}()
}

var (
	upgrader = gws.NewUpgrader(&Handler{}, &gws.ServerOption{
		ReadAsyncEnabled: true,
		CompressEnabled:  true,
	})
)
