package di

import (
	"learn/cursor/internal/config"
	"net/http"

	"github.com/gin-gonic/gin"
)

type App struct {
	Serv *http.Server
}

func NewApp(conf *config.Config, engine *gin.Engine) *App {
	serverConf := conf.Server
	return &App{
		Serv: &http.Server{
			Addr:    serverConf.Addr,
			Handler: engine,
		},
	}
}
