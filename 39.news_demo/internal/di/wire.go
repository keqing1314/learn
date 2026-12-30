// wire.go
//go:build wireinject
// +build wireinject

package di

import (
	"github.com/google/wire"
	"github.com/keqing1314/mews/internal/config"
	"github.com/keqing1314/mews/internal/container"
	"github.com/keqing1314/mews/internal/news"
	"github.com/keqing1314/mews/internal/router"
	"github.com/keqing1314/mews/pkg/db"
)

var AppSet = wire.NewSet(
	config.Load, // 配置文件加载
	db.Init,     // 数据库初始化
	// news模块
	news.NewService,
	news.NewHandler,
	// handler容器
	container.New,
	// 路由启动
	router.SetUp,
	// 构架app
	NewApp,
)

func InitializeApp() *App {
	wire.Build(AppSet)
	return nil
}
