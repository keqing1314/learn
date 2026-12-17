package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"sync"
	"time"
)

// fan-out fan-in
// 扇入，扇出 是一种并发模型用于描述goroutine和channel的数据流向
// fan-out 扇出，一个channel被多个goroutine读取，把任务分发出去
// fan-in 扇入，多个channel汇聚到一个channel，汇总多个并发结果
// 简单的理解就是 一对多（一个输入，多个处理者）和多对一（多个输出，一个汇聚点）

// fan-out扇出模拟
func fanOut(input <-chan func(id int), worker int) {
	var wg sync.WaitGroup

	for i := range worker {
		fn := func(id int) {
			for task := range input {
				task(id)
			}
		}
		wg.Go(func() {
			fn(i)
		})
	}

	wg.Wait()
}

// 感觉听起来挺高大上的，实际上就是用一个channel存储要处理的任务
// 然后创建多个协程从channel中去任务然后执行
// 这种情况，channel中的任务就是没有顺序的，不管任务执行的先后，都不会影响最终结果

// fan-in 扇入，多个channel的输出汇聚到一个channel中
func fanIn(channels ...<-chan string) <-chan string {
	out := make(chan string)
	var wg sync.WaitGroup

	for _, ch := range channels {
		fn := func(ch <-chan string) {
			for v := range ch {
				out <- v
			}
		}

		wg.Go(func() {
			fn(ch)
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func producer(s string) <-chan string {
	res := make(chan string)
	go func() {
		defer close(res)
		res <- s
	}()

	return res
}

func findPrime(done <-chan any, intStream <-chan int) <-chan any {
	primeStream := make(chan any)
	go func() {
		defer close(primeStream)
		for integer := range intStream {
			integer -= 1
			prime := true
			for divisor := integer - 1; divisor > 1; divisor-- {
				if integer%divisor == 0 {
					prime = false
					break
				}
			}
			if prime {
				select {
				case <-done:
					return
				case primeStream <- integer:
				}
			}
		}
	}()
	return primeStream
}

func take(done <-chan any, valurStream <-chan any, num int) <-chan any {
	takeStream := make(chan any)
	go func() {
		defer close(takeStream)
		for range num {
			select {
			case <-done:
				return
			case takeStream <- <-valurStream:
			}
		}
	}()
	return takeStream
}

func fanIn1(done <-chan any, channels ...<-chan any) <-chan any {
	var wg sync.WaitGroup
	out := make(chan any)
	fn := func(ch <-chan any) {
		for i := range ch {
			select {
			case <-done:
				return
			case out <- i:
			}
		}
	}

	for _, ch := range channels {
		wg.Go(func() {
			fn(ch)
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func repeatFn(done <-chan any, fn func() any) <-chan any {
	valueStream := make(chan any)
	go func() {
		defer close(valueStream)
		for {
			select {
			case <-done:
				return
			case valueStream <- fn():
			}
		}
	}()
	return valueStream
}

func toInt(done <-chan any, valueStream <-chan any) <-chan int {
	intStream := make(chan int)
	go func() {
		defer close(intStream)
		for v := range valueStream {
			select {
			case <-done:
				return
			case intStream <- v.(int):
			}
		}
	}()

	return intStream
}

func main() {
	taskFn := func(id int) {
		fmt.Printf("我是执行的任务%d\n", id)
		time.Sleep(time.Duration(rand.Intn(300)))
	}

	input := make(chan func(id int), 10)

	go func() {
		defer close(input) // 关闭channel
		for range 10 {
			input <- taskFn
		}
	}()
	fanOut(input, cap(input))

	s1 := producer("刻晴")
	s2 := producer("钟离")
	s3 := producer("甘雨")

	for v := range fanIn(s1, s2, s3) {
		fmt.Println(v)
	}

	randNum := func() any {
		return rand.Intn(1000)
	}
	done := make(chan any)
	defer close(done)
	// 这里的done是这个并发设计得关键
	// 但是这里存在不足之处，就是这个是在main函数中延迟调用
	// 如果是后端服务，这个main函数不会退出，这个defer就没有作用了，导致流会被阻塞
	// 从而出现goroutine leak也就是泄露的问题
	// close来实现关闭很巧妙，利用来协程关闭后，就可以读取到默认零值的特性
	// 当这个done channel被关闭的时候就会广播所有的监听done的协程
	// 所有协程就能读取到值，然后全部退出
	start := time.Now()
	randIntStream := toInt(done, repeatFn(done, randNum))
	fmt.Printf("cpu核心数=%v\n", runtime.NumCPU())
	chanArr := make([]<-chan any, runtime.NumCPU())
	for i := range runtime.NumCPU() {
		chanArr[i] = findPrime(done, randIntStream)
	}
	for prime := range take(done, fanIn1(done, chanArr...), 10) {
		fmt.Println(prime)
	}
	fmt.Printf("总共耗时:%v\n", time.Since(start))
}
