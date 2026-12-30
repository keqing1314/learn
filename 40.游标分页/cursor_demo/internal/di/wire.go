// wire.go
//go:build wireinject
// +build wireinject

package di

import (
	"learn/cursor/internal/config"
	"learn/cursor/internal/container"
	"learn/cursor/internal/news"
	"learn/cursor/internal/router"
	"learn/cursor/pkg/db"

	"github.com/google/wire"
)

var AppSet = wire.NewSet(
	config.Load, // 配置文件
	db.Load,     // 数据库连接
	// 服务和handler
	news.NewService,
	news.NewHandler,
	// handelr容器
	container.New,
	// 路由处理
	router.SetUp,
	// 构建app
	NewApp,
)

func InitializeApp() *App {
	wire.Build(AppSet)
	return nil
}
