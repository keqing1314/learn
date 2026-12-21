package main

import (
	"context"
	"errors"
	"fmt"
	"learn/gin-demo/internal/di"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var srvCloseErr = http.ErrServerClosed

// 这就是一个完整的gin web后端项目的大致结构
// 当然还可以更加完善，比如router中的中间件可以单独提取成一个package
// 这里没有使用数据库，后续可以增加db包，redis包之类的
// 根据自己的喜好可以将repo层提取出来，由service依赖，repo层依赖db

// di 依赖注入这是一种很好的方式，将依赖交给第三方来实现注入
// wire很简单，其实和手写没有区别，没有使用容器来保存，没有反射处理
// 就是一个代码生成器，你不用手写了，wire 一键生成，但是你要写好Set依赖
// 你要用什么依赖，注意依赖的类型要一致，不能一个返回结构体，一个依赖指针
// 那样的话就会报错，wire就会生成失败

// 我的项目结构不一定是最好的，我个人认为这样很清晰，我不喜欢超大三层架构
// service分模块来写也方便后续的微服务优化，如果业务需要
// 还是那句话，不是是一个项目就要上微服务，先看业务量是否达标，很多情况没必要
// 当然公司已经有成熟的架构另说，不需要自己从零开始搭建，工程化的微服务的确方便
// 比如安全服务直接导入，不过我公司的微服务架构师java的，而且使用的openfeign来远程调用
// 通用性很高，可以集成go服务，c++服务，python服务

func main() {

	app := di.InitializeApp()

	go func() {
		if err := app.Srv.ListenAndServe(); err != nil && !errors.Is(err, srvCloseErr) {
			log.Fatalf("启动服务失败:( %s", err.Error())
		}
	}()
	fmt.Println("服务启动成功:)")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("收到关闭指令,正在关闭服务...")
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel() // 保险起见延迟调用

	if err := app.Srv.Shutdown(ctx); err != nil {
		log.Fatal("服务强制关闭!")
	}
	fmt.Println("服务关闭成功!")
}
