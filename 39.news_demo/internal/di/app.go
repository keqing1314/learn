package di

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/keqing1314/mews/internal/config"
)

type App struct {
	Server *http.Server
}

func NewApp(cfg *config.Config, engine *gin.Engine) *App {
	return &App{
		Server: &http.Server{
			Addr:    cfg.Server.Addr,
			Handler: engine,
		},
	}
}
