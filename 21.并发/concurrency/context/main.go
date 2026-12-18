package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// context 是一种并发控制的方式
// 可以优雅的在多协程种传递信息，控制并发
// 比如控制程序优雅退出，在pipeline中提到过使用 done channel来实现关闭退出协程
// 但是context更适合干这个工作

// 重复执行函数
func repeatFn(ctx context.Context, fn func() int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				fmt.Println("repeatFn退出了")
				return
			case out <- fn():
			}
		}
	}()
	return out
}

// take获取函数
func take(ctx context.Context, intStream <-chan int, num int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for range num {
			select {
			case <-ctx.Done():
				return
			case out <- <-intStream:
			}
		}
	}()

	return out
}

func main() {
	randNum := func() int {
		return rand.Int()
	}

	ctx, cancel := context.WithCancel(context.Background())
	for v := range take(ctx, repeatFn(ctx, randNum), 10) {
		fmt.Println(v)
	}
	cancel()

	time.Sleep(time.Second)
	// 上面示例中repeatFn中使用的时for循环，没有结束条件
	// 在select的channel多路复用中监听ctx上下文的取消
	// 收到取消才能退出
	// 2476384236101798311
	// 2113088982312133541
	// 5971423786947293126
	// 1284768121505422181
	// 7122587156088698873
	// 764571249604370681
	// 6550751674586145999
	// 329976988048102010
	// 895564849310057942
	// 9002772493532043959
	// repeatFn退出了

	// 另外还有WithDeadline和WithTimeOut这都是定时取消的，用于定时操作
	// WithValue这个可以存储键值信息，在协程传递，最常见的使用场景就是gin web框架中gin.Context
	// 请求的数据都在这里面
	ctx = context.WithValue(context.Background(), "file", []byte("黑丝de诱惑, 邻居的妻子"))
	valueCtxFn(ctx)
}

func valueCtxFn(ctx context.Context) {
	if v, ok := ctx.Value("file").([]byte); ok {
		fmt.Println(string(v))
	}
}
