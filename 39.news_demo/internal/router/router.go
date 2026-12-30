package router

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/keqing1314/mews/internal/container"
)

func SetUp(c *container.Container) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	// 提供前端页面，兼容在项目根目录和 cmd/server 目录下启动
	if _, err := os.Stat("web/index.html"); err == nil {
		engine.StaticFile("/", "web/index.html")
	} else {
		// server.go目录启动兼容
		engine.StaticFile("/", "../../web/index.html")
	}

	api := engine.Group("/api")
	api.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	news := api.Group("/news")
	{
		news.POST("/create", c.News.Add)
		news.GET("/get")
		news.GET("/list", c.News.List)
	}

	return engine
}
