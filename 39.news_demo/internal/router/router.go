package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetUp() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	api := engine.Group("/api")
	api.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	news := api.Group("/news")
	{
		news.GET("/get")
	}

	return engine
}
