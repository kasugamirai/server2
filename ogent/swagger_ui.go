package ogent

import (
	"embed"
	"github.com/benbjohnson/hashfs"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"net/http"
)

//go:embed web
var swaggerFS embed.FS

func AddSwaggerUI(rootRouter *chi.Mux) {
	// TODO 首页文件改成使用参数控制的模版
	rootRouter.Group(func(r chi.Router) {
		r.Use(middleware.Compress(5))
		r.Use(middleware.BasicAuth("doc", map[string]string{
			"dev": "dev2023",
		}))
		redirectToIndex := http.RedirectHandler("/web/index.html", http.StatusMovedPermanently)
		r.Handle("/web", redirectToIndex)
		r.Handle("/web/", redirectToIndex)
		r.Handle("/web/*", hashfs.FileServer(hashfs.NewFS(swaggerFS)))
	})
}
