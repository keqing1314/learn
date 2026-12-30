package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/keqing1314/mews/internal/di"
)

var ErrServClosed = http.ErrServerClosed

func main() {
	app := di.InitializeApp()

	go func() {
		if err := app.Server.ListenAndServe(); err != nil && !errors.Is(err, ErrServClosed) {
			log.Fatalf("服务启动失败:%v", err)
		}
	}()
	log.Println("服务启动成功 :)")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("收到关闭指令，正在优雅关闭服务中...")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	if err := app.Server.Shutdown(ctx); err != nil {
		log.Fatal("服务强制关闭!")
	}
	log.Println("服务成功关闭 Bye!")
}
