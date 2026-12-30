package db

import (
	"log/slog"
	"os"

	"github.com/keqing1314/mews/internal/config"
	"github.com/keqing1314/mews/internal/news"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func Init(cfg *config.Config) *gorm.DB {
	// 读取数据库连接配置
	dbConf := cfg.Database

	db, err := gorm.Open(mysql.Open(dbConf.DSN), &gorm.Config{})
	if err != nil {
		slog.Error("数据库连接失败", slog.Any("error", err))
		os.Exit(1)
	}

	// 自动迁移表结构
	if err := db.AutoMigrate(&news.News{}); err != nil {
		slog.Error("数据表迁移失败", slog.Any("error", err))
		os.Exit(1)
	}

	return db
}
