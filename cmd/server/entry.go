package server

import (
	"context"
	"embed"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/robfig/cron/v3"

	"freefrom.space/nobot/api"
	"freefrom.space/nobot/base"
	"freefrom.space/nobot/core"
	"freefrom.space/nobot/graph"

	"freefrom.space/nobot/core/migrate"
	"github.com/benbjohnson/hashfs"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/rs/zerolog/pkgerrors"
)

func Main(swaggerFS *embed.FS) {
	ConfigZeroLog()

	log.Info().
		Str("app", "nobot express").
		Msg("App starting.")

	config := base.GlobalConfig()

	entDrive, db := base.OpenEntClientWithPGX(config.Config().DbURL)
	entClient := core.NewClient(core.Driver(entDrive))
	defer func() { _ = entClient.Close() }()

	// 创建/迁移db schema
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

	dbClient := entClient.Debug() // 开启 DB的调试模式

	appHandler, cleanup := api.NewAppHandler(dbClient, db)
	defer cleanup()

	// 配置路由
	rootRouter := chi.NewRouter()
	rootRouter.Use(cors.AllowAll().Handler)
	rootRouter.Get("/", SimpleIndex(config.Config()))
	rootRouter.Mount("/debug", middleware.Profiler())

	// web embed FS
	rootRouter.Group(func(r chi.Router) {
		r.Use(middleware.Compress(5))
		redirectToIndex := http.RedirectHandler("/web/index.html", http.StatusMovedPermanently)
		r.Handle("/web", redirectToIndex)
		r.Handle("/web/", redirectToIndex)
		r.Handle("/web/*", hashfs.FileServer(hashfs.NewFS(swaggerFS)))
	})

	graphHttpServer := handler.NewDefaultServer(
		graph.NewExecutableSchema(
			graph.Config{
				Resolvers: &graph.Resolver{
					Handler: appHandler,
				},
			}),
	)

	rootRouter.Handle(PathGraphQL, graphHttpServer)
	rootRouter.Handle(PathPlayground, playground.Handler("nobot express playground", PathGraphQL))

	server := &http.Server{Addr: config.Config().ListenAddr, Handler: rootRouter}
	sc := make(chan error)
	go func() {
		log.Info().Str("Addr", config.Config().ListenAddr).Msg("Listen and Serve.")
		sc <- server.ListenAndServe()
	}()

	var gracefulShutdown = make(chan os.Signal, 1)
	signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)

	c := cron.New(cron.WithSeconds())
	/*
		/ slash: increments of ranges
		* asterisk: all
		, comma: to separate items of a list
		- dash: defines ranges
		# ┌───────────── second
		# │ ┌───────────── minute (0 - 59) * , -
		# │ │ ┌───────────── hour (0 - 23) * , -
		# │ │ │ ┌───────────── day of the month (1 - 31) * , - ? L W
		# │ │ │ │ ┌───────────── month (1 - 12) * , -
		# │ │ │ │ │ ┌───────────── day of the week (0 - 6) (Sunday to Saturday;
		# │ │ │ │ │ │                                   7 is also Sunday on some systems)
		# │ │ │ │ │ │
		# │ │ │ │ │ │
		# * * * * * * <command to execute>
	*/
	eid, err := c.AddFunc("0/30 * * * * *", func() {
	})
	if err != nil {
		log.Err(err).Send()
	} else {
		log.Info().
			Int("entry id", int(eid)).
			Msg("")
	}
	c.Start()
	//go api.BotMain()

	select {
	case serverDone := <-sc:
		log.Info().Err(serverDone).Msg("Server stopped.")
	case quitting := <-gracefulShutdown:
		c.Stop()

		log.Info().Str("signal", quitting.String()).Msg("Shutdown server.")

		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
		defer cancel()
		err := server.Shutdown(shutdownCtx)
		if err != nil {
			log.Err(err).Msg("Server shutdown failed.")
		} else {
			log.Info().Msg("Server shutdown ok.")
		}
	}
}

func SimpleIndex(config *base.Config) http.HandlerFunc {
	count := 0
	return func(w http.ResponseWriter, r *http.Request) {
		count += 1
		w.WriteHeader(200)
		_, err := fmt.Fprintf(w, "env: %s, db url: %s, ok. %d",
			config.AppMode, config.DbURL, count)
		if err != nil {
			log.Err(err).Msg("write http response body failed")
		}
	}
}

func ConfigZeroLog() {

	zerolog.ErrorStackMarshaler = pkgerrors.MarshalStack
	httplog.Configure(httplog.Options{
		LogLevel: "trace",
		JSON:     false,
		SkipHeaders: []string{
			"requestPath",
			"user-agent",
			"sec-ch-ua",
			"sec-ch-ua-platform",
			"sec-ch-ua-mobile",
			"Sec-Fetch-Dest",
			"Sec-Fetch-Mode",
			"Sec-Fetch-Site",
		},
	})
}

const (
	PathGraphQL    = "/GraphQL"
	PathPlayground = "/playground"
)
