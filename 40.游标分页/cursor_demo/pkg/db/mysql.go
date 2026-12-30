package db

import (
	"learn/cursor/internal/config"
	"log"
	"sync"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var (
	db   *gorm.DB
	once sync.Once
	err  error
)

func initDB(conf *config.Config) (*gorm.DB, error) {
	dbConf := conf.Database

	db, err := gorm.Open(mysql.Open(dbConf.DSN), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	return db, nil
}

func Load(conf *config.Config) *gorm.DB {
	once.Do(func() {
		if db == nil {
			db, err = initDB(conf)
			if err != nil {
				log.Fatalf("数据库连接失败:%v", err)
			}
		}
	})
	return db
}
