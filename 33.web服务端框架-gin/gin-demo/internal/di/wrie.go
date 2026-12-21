// wire.go
//go:build wireinject
// +build wireinject

package di

import (
	"learn/gin-demo/internal/config"
	"learn/gin-demo/internal/container"
	"learn/gin-demo/internal/router"
	"learn/gin-demo/internal/service/order"
	"learn/gin-demo/internal/service/user"

	"github.com/google/wire"
)

var AppSet = wire.NewSet(
	// 配置
	config.Load,
	// user服务
	user.NewService,
	user.NewHandler,
	// order服务
	order.NewService,
	order.NewHandler,
	// handler容器
	container.NewContainer,
	// 路由
	router.SetUp,
	// app
	NewApp,
)

func InitializeApp() *App {
	wire.Build(AppSet)
	return nil
}
