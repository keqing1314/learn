package router

import (
	"learn/cursor/internal/container"
	"net/http"
	"os"
	"path/filepath"

	"github.com/gin-gonic/gin"
)

func SetUp(c *container.Container) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	// 加载静态资源，兼容在根目录和server中启动
	webDir := "web"
	if _, err := os.Stat(filepath.Join(webDir, "index.html")); err != nil {
		webDir = filepath.Join("..", "..", "web")
	}
	engine.Static("/static", filepath.Join(webDir, "static"))
	engine.StaticFile("/", filepath.Join(webDir, "index.html"))
	engine.StaticFile("/edit", filepath.Join(webDir, "edit.html"))

	api := engine.Group("/api")
	api.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong!",
		})
	})

	news := api.Group("/news")
	{
		news.POST("/create", c.News.Add)
		news.GET("/list", c.News.List)
	}

	return engine
}
