package cmd

import (
	"context"
	"fmt"
	og "freefrom.space/nobot/ogent"
	"freefrom.space/nobot/ogent/vp"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httplog"
	"github.com/rs/zerolog/log"
	"github.com/urfave/cli/v2"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func CommonIndex() http.HandlerFunc {
	count := 0

	return func(w http.ResponseWriter, r *http.Request) {
		count += 1
		w.WriteHeader(200)
		_, _ = fmt.Fprintf(w, "ok. %d", count)
	}
}

type ApiHandler struct {
}

func (p *ApiHandler) AddVerifiedInfo(ctx context.Context) (*ogent.AddVerifiedInfoOK, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) GetVerifiedInfoList(ctx context.Context) ([]ogent.GetVerifiedInfoListOKItem, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) RemoveVerifiedInfo(ctx context.Context) (*ogent.RemoveVerifiedInfoOK, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) AddVerifiedUser(ctx context.Context, req []ogent.AddVerifiedUserReqItem) (*ogent.AddVerifiedUserOK, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) GetVerifiedUserList(ctx context.Context) ([]ogent.GetVerifiedUserListOKItem, error) {
	//TODO implement me
	panic("implement me")
}

func (p *ApiHandler) RemoveVerifiedUser(ctx context.Context, req []ogent.RemoveVerifiedUserReqItem) (*ogent.RemoveVerifiedUserOK, error) {
	//TODO implement me
	panic("implement me")
}

type AppSecurityHandler struct {
}

type appCtxKey struct{}

var (
	ctxValueKey = &appCtxKey{}
)

func (p *AppSecurityHandler) HandleSecurityScheme(ctx context.Context,
	operationID string, token ogent.SecurityScheme) (context.Context, error) {
	return context.WithValue(ctx, ctxValueKey, ""), nil
}

var _ ogent.Handler = (*ApiHandler)(nil)
var _ ogent.SecurityHandler = (*AppSecurityHandler)(nil)

var Api = &cli.Command{
	Name:  "api",
	Usage: "starting a http API",
	Action: func(ctx *cli.Context) error {
		logger := httplog.NewLogger("vu")

		apiHandler := &ApiHandler{}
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

		rootRouter := chi.NewRouter()
		rootRouter.Use(cors.AllowAll().Handler)
		rootRouter.Get("/", CommonIndex())
		rootRouter.Group(func(openAPIRouter chi.Router) {
			openAPIRouter.Use(httplog.RequestLogger(logger))
			openAPIRouter.Use(middleware.PathRewrite("/api/", "/"))
			openAPIRouter.Handle("/api/*", ogentServer)
		})
		og.AddSwaggerUI(rootRouter)

		la := "0.0.0.0:8002"
		server := &http.Server{Addr: la, Handler: rootRouter}
		sc := make(chan error)
		go func() {
			log.Info().Str("Addr", la).Msg("Listen and Serve.")
			sc <- server.ListenAndServe()
		}()

		var gracefulShutdown = make(chan os.Signal, 1)
		signal.Notify(gracefulShutdown, syscall.SIGQUIT, syscall.SIGINT, syscall.SIGTERM)

		select {
		case serverDone := <-sc:
			log.Info().Err(serverDone).Msg("Server stopped.")
		case quitting := <-gracefulShutdown:
			log.Info().Str("signal", quitting.String()).Msg("Shutdown server.")
			shutdownCtx, cancel := context.WithTimeout(context.Background(), time.Second*1)
			defer cancel()
			_ = server.Shutdown(shutdownCtx)
			log.Info().Msg("Server shutdown ok.")
		}
		return nil
	},
}
