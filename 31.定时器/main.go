package main

import (
	"fmt"
	"log"
	"time"

	"github.com/robfig/cron/v3"
)

// 这里介绍两种定时器timer和ticker

func main() {
	fmt.Println("创建延时timer")
	timer := time.NewTimer(time.Second * 2)
	<-timer.C
	fmt.Println("两秒后打印")
	// 这里创建一个定时器timer，设置超时时间是2秒，<-timer.C阻塞，直到两秒后程序执行后面的逻辑
	// 也就是可以将阻塞后面的逻辑实现延迟执行

	// Stop 停止timer，没到超时时间返回true，过来超时时间返回false
	// Reset 重置超时时间,对于已过期或是已经停止的timer可以重新设置让其生效
	fmt.Println(timer.Stop()) // flase
	timer.Reset(time.Second * 3)
	fmt.Println(timer.Stop()) // true
	fmt.Println("创建定时ticker")
	// ticker := time.NewTicker(time.Second * 1)
	// after := time.After(time.Second * 10)

	// for {
	// 	select {
	// 	case <-ticker.C:
	// 		fmt.Println("执行")
	// 	case <-after:
	// 		fmt.Println("超时")
	// 		return
	// 	}
	// }

	// 这两个很实用比如我要创建一个定时函数，每天凌晨执行一次刷新数据或者收集日志的逻辑
	// 就可以使用这两个定时器
	// 但是一般我们不折磨自己呀，直接使用使用 cron 库（生产环境首选）
	// 这是 Go 生态中最成熟、最省心的方案，推荐 github.com/robfig/cron/v3
	// t, _ := time.LoadLocation("Asia/Shanghai")
	c := cron.New(cron.WithLocation(time.Local))
	// 标准 5 字段：分 时 日 月 周 → 每天 3:00 执行
	_, err := c.AddFunc("0 3 * * *", func() {
		log.Println("执行每日凌晨3点任务")
	})
	if err != nil {
		log.Println(err)
	}

	c.Start()
	select {} // 阻塞主 goroutine
	// 这种方式更加的成熟，也是我在生产开发中用的方法
}
