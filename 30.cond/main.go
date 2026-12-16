package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// Cond 条件变量，用于在不满足条件的时候将锁挂起，满足条件唤醒获得锁
// 是一种并发空的并发原语，要结合锁一起使用

var (
	mux  sync.Mutex
	cond = sync.NewCond(&mux)
	s    = make([]int, 0, 10)
)

// 这里模拟一个生产者pfn和一个消费者cfn

func pfn() {
	mux.Lock()
	for len(s) == cap(s) {
		fmt.Println("生产者释放锁")
		cond.Wait()
	}
	item := rand.Intn(100)
	s = append(s, item)
	fmt.Printf("生成数据: %d\n", item)
	cond.Signal() // 唤醒消费者
	mux.Unlock()
}

func cfn() {
	mux.Lock()
	for len(s) == 0 {
		fmt.Println("消费者释放锁")
		cond.Wait()
	}
	item := s[0]
	s = s[1:]
	fmt.Printf("取出数据：%d\n", item)
	cond.Signal() // 唤醒生产者
	mux.Unlock()
}

func main() {
	// var wg sync.WaitGroup

	// wg.Add(2)

	// go func() {
	// 	defer wg.Done()
	// 	for range 10 {
	// 		pfn()
	// 		time.Sleep(150 * time.Millisecond)
	// 	}
	// }()

	// go func() {
	// 	defer wg.Done()
	// 	for range 10 {
	// 		cfn()
	// 		time.Sleep(200 * time.Millisecond)
	// 	}
	// }()

	// wg.Wait()

	chanfn()

}

// 上面写了一大堆，这只是展示Cond条件变量如何使用
// 这种消费者生成者模型使用channel更好
// 而且使用起来更简单，go CSP模型就是适合这种场景

func chanfn() {
	var wg sync.WaitGroup
	wg.Add(2)

	ch := make(chan int, 10)

	go func() {
		defer func() {
			wg.Done()
			close(ch)
		}()
		for range 10 {
			i := rand.Intn(10)
			ch <- i
			fmt.Println("发送数据", i)
			time.Sleep(100 * time.Millisecond)
		}
	}()

	go func() {
		defer wg.Done()
		for range 10 {
			v, ok := <-ch
			time.Sleep(150 * time.Millisecond)
			if ok {
				fmt.Println("收到数据", v)
			}
		}
	}()

	wg.Wait()
}
