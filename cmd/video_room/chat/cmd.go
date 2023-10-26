package chat

import (
	"context"
	"errors"
	"fmt"
	"freefrom.space/nobot/cmd/internal"
	"freefrom.space/nobot/cmd/video_room/chat/fsm"
	"github.com/asynkron/protoactor-go/actor"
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
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/samber/lo"
	"github.com/urfave/cli/v2"

	"freefrom.space/nobot/base"
	"freefrom.space/nobot/chat"
	"freefrom.space/nobot/chat/migrate"
	og "freefrom.space/nobot/ogent"
	ogent "freefrom.space/nobot/ogent/room"
)

type (
	Config struct {
		AppMode   string
		DbURL     string
		DbMigrate bool
		Port      int
		LogLevel  zerolog.Level
		Verbose   bool
		ApiPrefix string
	}
)

func CommonIndex() http.HandlerFunc {
	count := 0
	return func(w http.ResponseWriter, r *http.Request) {
		count += 1
		w.WriteHeader(200)
		_, _ = fmt.Fprintf(w, "ok. %d\n", count)
	}
}

var verboseCount int

var ServiceCmd = &cli.Command{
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
			Name:     "mode",
			Category: "misc",
			Usage:    "app mode: dev/stg/prod",
			Value:    "dev",
			Action: func(c *cli.Context, s string) error {
				if lo.Contains([]string{"dev", "stg", "prod"}, s) {
					return nil
				}
				return fmt.Errorf("app mode should be one of dev/stg/prod, but %s found", s)
			},
		},
	},
	Action: CmdMain,
}

var DevCmd = &cli.Command{
	Name:   "dev",
	Usage:  "testing api",
	Action: DevCmdAction,
}

func DevCmdAction(cliCtx *cli.Context) error {
	internal.ConfigZeroLog()
	//file, err := os.Create("trace.out")
	//if err != nil {
	//	return err
	//}
	//defer func(file *os.File) {
	//	_ = file.Close()
	//}(file)
	//_ = trace.Start(file)
	//defer trace.Stop()

	system := actor.NewActorSystem()
	props := actor.PropsFromProducer(fsm.NewRoomControllerProducer)
	pid := system.Root.Spawn(props)
	system.Root.Send(pid, &fsm.CreateRoomParam{CalleePubKey: "Roger"})
	system.Root.Send(pid, &fsm.CreateRoomParam{CalleePubKey: "hello"})

	if res, err := system.Root.RequestFuture(pid, &fsm.CreateRoomParam{CalleePubKey: "1"}, time.Second).Result(); err != nil {
		return err
	} else {
		log.Info().Bool("r", res.(bool)).Msg("resp")
	}

	if res, err := system.Root.RequestFuture(pid, &fsm.CreateRoomParam{CalleePubKey: "12"}, time.Second).Result(); err != nil {
		return err
	} else {
		log.Info().Bool("r", res.(bool)).Msg("resp")
	}

	go func() {
		log.Info().Msg("goroutine start")
		if res, err := system.Root.RequestFuture(pid, &fsm.CreateRoomParam{CalleePubKey: "123"}, time.Second).Result(); err != nil {
			log.Err(err).Msg("request result err")
		} else {
			log.Info().Bool("r", res.(bool)).Msg("go routine resp")
		}
	}()

	time.Sleep(time.Microsecond * 1000)
	f := system.Root.PoisonFuture(pid)
	_ = f.Wait()
	system.Shutdown()
	return nil
}

func CmdMain(cliCtx *cli.Context) error {
	internal.ConfigZeroLog()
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
	config.LogLevel = logLevel

	log.Logger = log.Level(logLevel)

	log.Debug().
		Str("mode", config.AppMode).
		Str("log level", logLevel.String()).
		Msg("app config")

	entDrive, db := base.OpenEntClientWithPGX(config.DbURL)
	entClient := chat.NewClient(chat.Driver(entDrive))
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
	system := actor.NewActorSystem()
	//props := actor.PropsFromProducer(fsm.NewRoomControllerProducer)
	//pid := system.Root.Spawn(props)

	ws, err := NewWsServer(entClient, system, 1)
	if err != nil {
		log.Fatal().Err(err).Msg("config error")
	}
	apiHandler := NewOgentHandler(config, entClient, db, ws)
	ash := &AppSecurityHandler{}
	ogentServer, err := ogent.NewServer(
		apiHandler, ash, ogent.WithMaxMultipartMemory(32<<20), // 32 MB
	)
	if err != nil {
		log.Fatal().Err(err).Msg("New ogent server failed.")
	}

	// 此函数会修改全局的日志配置, 暂时不使用. 后续程序结构优化后,app不使用全局的日志
	//logger := httplog.NewLogger(config.ApiPrefix)
	logger := log.Logger

	rootRouter := chi.NewRouter()
	rootRouter.Use(cors.AllowAll().Handler)
	rootRouter.Get("/", CommonIndex())
	rootRouter.Group(func(openAPIRouter chi.Router) {
		openAPIRouter.Use(httplog.RequestLogger(logger))
		openAPIRouter.Use(middleware.PathRewrite("/"+config.ApiPrefix+"/", "/"))
		openAPIRouter.Handle("/"+config.ApiPrefix+"/*", ogentServer)
	})
	rootRouter.Handle("/ws", ws)
	og.AddSwaggerUI(rootRouter)

	var server *http.Server
	listenAddr := fmt.Sprintf("0.0.0.0:%d", config.Port)
	server = &http.Server{Addr: listenAddr, Handler: rootRouter}
	go func() {
		log.Info().Str("Addr", listenAddr).Msg("Listen and Serve.")
		err := server.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			log.Info().Msg("Server closed")
		} else {
			log.Info().Err(err).Msg("Server stopped ok")
		}
	}()

	var gracefulShutdown = make(chan os.Signal, 1)
	signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)

	select {
	case quitting := <-gracefulShutdown:
		log.Info().Str("received signal", quitting.String()).Msg("Shutdown server.")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Err(err).Msg("http server shutdown with error.")
		} else {
			log.Info().Msg("shutdown http server ok")
		}
	}
	return nil
}
