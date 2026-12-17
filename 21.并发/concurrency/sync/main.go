package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {
	waitGroupFn()
	onceFn()
	lockFn()
	// deadlockFn()
	deadlockFn1()
}

// 这个函数用来示例sync.WaitGroup的用法
func waitGroupFn() {
	// WaitGroup是用来实现一个协程等待多个协程的一个并发原语
	// 目前的版本提供了4个方法
	// Done Add Wait Go
	// 内部结构体维护了一个计数器
	// Done就是计数器减一，Add就是计数器加，Wait就是等待如果计数器不会0 就会阻塞线程
	// Go就是一个函数回调方法，内部封装了一个Add 和Done，这是后来新增的

	var wg sync.WaitGroup

	fn := func() {
		defer wg.Done() // 计数器减1
		fmt.Println("我是子协程执行逻辑")
	}

	wg.Add(1) // 计数器添加1
	go fn()

	for range 10 {
		wg.Go(func() {
			fmt.Println("我是go执行的子协程")
		})
	}

	wg.Wait() // 等待
	fmt.Println("waitGroupFn执行协程")
}

type Config struct{}

var (
	instance *Config
	once     sync.Once
)

// 这个函数用来展示sync.Once的用法
func onceFn() {
	// 在项目开发中，很多情况很多逻辑只需要执行一次
	// 尤其是项目工程里面的配置文件加载，我们只需要加载一次
	// 将其保存在内存中，下次使用直接从内存中那就行了，
	// 如果熟悉java的朋友，这个就是java中单例模式，通过双重锁检定就可以在多线程下并发安全
	// go中如何处理呢，sync.Once就是处理这个的

	initConfig := func() *Config {
		if instance == nil {
			once.Do(func() {
				instance = &Config{}
			})
		}
		return instance
	}

	initConfig() // 执行初始化函数
	// 这里再并发情况下也只会初始化一次配置

}

var (
	count  int
	lock   sync.Mutex
	rwlock sync.RWMutex
)

// 这个函数是用来展示sync.Mutex和sync.RWMutex
func lockFn() {
	var wg sync.WaitGroup
	mutexFn := func() {
		add := func() {
			lock.Lock()
			defer lock.Unlock()
			count++
		}

		for range 10000 {
			wg.Go(add)
		}

		wg.Wait()
		fmt.Println(count, count == 10000)
	}

	mutexFn()

	// 还有种读写锁，适用于读多写少的情况
	// 读读不互斥，读写互斥
	num := 0

	rwmeutxFn := func() {
		writeFn := func() {
			rwlock.Lock()
			defer rwlock.Unlock()
			num += rand.Intn(10)
			fmt.Println("写入数据", num)
		}

		readFn := func() {
			rwlock.RLock()
			defer rwlock.RUnlock()
			fmt.Println("读取数据", num)
		}

		for range 10 {
			wg.Go(writeFn)
		}

		for range 1000 {
			wg.Go(readFn)
		}

		wg.Wait()
	}

	rwmeutxFn()
}

func deadlockFn() {
	// 说到锁了，那么就会说到死锁问题
	// 简单说就是两个或以上的像协程对同一个资源互相争夺，互相等待状态
	fn := func(lock sync.Mutex) {
		lock.Unlock()
		defer lock.Unlock()
		fmt.Println("内部操作")
	}

	var lock sync.Mutex
	defer lock.Unlock()
	fn(lock)
	// fatal error: sync: unlock of unlocked mutex

	// goroutine 1 [running]:
	// internal/sync.fatal({0x7ff76498dc93?, 0x1?})
	//         C:/Program Files/Go/src/runtime/panic.go:1205 +0x18
	// internal/sync.(*Mutex).unlockSlow(0x1fde6621e808, 0xffffffff)
	//         C:/Program Files/Go/src/internal/sync/mutex.go:204 +0x35
	// internal/sync.(*Mutex).Unlock(...)
	//         C:/Program Files/Go/src/internal/sync/mutex.go:198
	// sync.(*Mutex).Unlock(...)
	//         C:/Program Files/Go/src/sync/mutex.go:65
	// main.deadlockFn.func1({{}, {0x0, 0x0}})
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:136 +0x53
	// main.deadlockFn()
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:143 +0x62
	// main.main()
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:13 +0x1e
	// exit status 2
	// 这样就会触发死锁，复制锁的时候复制锁的状态，加锁和解锁不成对

}

func deadlockFn1() {
	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup
	// 这就是两个互相等待情况
	// 两个协程请求两个锁，互相请求对方持有的锁，形成互相等待的情况出现

	wg.Add(2)
	go func() {
		defer wg.Done()
		mu1.Lock()
		defer mu1.Unlock()
		fmt.Println("A")
		time.Sleep(time.Second)

		mu2.Lock()
		defer mu2.Unlock()
	}()

	go func() {
		defer wg.Done()
		mu2.Lock()
		defer mu2.Unlock()
		fmt.Println("B")
		time.Sleep(time.Second)

		mu1.Lock()
		defer mu1.Unlock()
	}()

	wg.Wait()

}

// 死锁发生的四个条件
// 相互排斥
// 等待条件
// 没有抢占
// 循环等待
