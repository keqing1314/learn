package di

import (
	"learn/gin-demo/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type App struct {
	Srv *http.Server
}

func NewApp(cfg *config.Config, engine *gin.Engine) *App {
	return &App{
		Srv: &http.Server{
			Addr:    cfg.Addr,
			Handler: engine,
		},
	}
}
