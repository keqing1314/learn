package router

import (
	"learn/gin-demo/internal/container"
	"learn/gin-demo/internal/response"

	"github.com/gin-gonic/gin"
)

func SetUp(c *container.Container) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	api := engine.Group("/api")
	api.Use(ConcurrencyLimit(100))

	user := api.Group("/user")
	{
		user.GET("/list", c.User.List)
		user.GET("/get", c.User.GetByUsername)
		user.POST("/add", c.User.Add)
		user.POST("/remove", c.User.Remove)
	}

	order := api.Group("/order")
	{
		order.GET("/get", c.Order.List)
	}

	return engine
}

func ConcurrencyLimit(max int) gin.HandlerFunc {
	limit := make(chan struct{}, max)

	return func(ctx *gin.Context) {
		select {
		case limit <- struct{}{}:
		default:
			response.TooManyRequest(ctx)
			return
		}

		defer func() {
			<-limit
		}()

		ctx.Next()
	}
}
