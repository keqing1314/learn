package main

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"sync"
)

// 这里创建一个有意思的生成器

// repeat生成器,可以重复输出同一个值或者一个类值
func repeat(done <-chan struct{}, values ...any) <-chan any {
	out := make(chan any)

	go func() {
		defer close(out)
		for {
			for _, val := range values {
				select {
				case <-done:
					return
				case out <- val:
				}
			}
		}
	}()

	return out
}

// repeatFn 重复执行某个函数
func repeatFn[T any](done <-chan struct{}, fn func() T) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case out <- fn():
			}
		}
	}()

	return out
}

// take获取函数
func take[T any](done <-chan struct{}, valueStream <-chan T, num int) <-chan T {
	out := make(chan T)

	go func() {
		defer close(out)
		for range num {
			select {
			case <-done:
				return
			case out <- <-valueStream:
			}
		}
	}()

	return out
}

// primeFinder 一个查找素数的函数
func primeFinder(done <-chan struct{}, intStream <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		for i := range intStream {
			i -= 1
			prime := true
			for d := i - 1; d > 1; d-- {
				if i%d == 0 {
					prime = false
					break
				}
			}
			if prime {
				select {
				case <-done:
					return
				case out <- i:
				}
			}
		}
	}()

	return out
}

func fanIn[T any](done <-chan struct{}, channels ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup

	for _, ch := range channels {
		wg.Go(func() {
			for i := range ch {
				select {
				case <-done:
					return
				case out <- i:
				}
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// orDone
func orDone(done <-chan struct{}, ch <-chan any) <-chan any {
	out := make(chan any)
	go func() {
		defer close(out)
		for {
			select {
			case <-done:
				return
			case v, ok := <-ch:
				if !ok {
					return
				}
				select {
				case out <- v:
				case <-done:
				}
			}
		}
	}()
	return out
}

func main() {
	done := make(chan struct{})
	defer close(done)

	for v := range take(done, repeat(done, 1, 2, 3), 10) {
		fmt.Println(v)
	}

	randNum := func() any {
		return rand.Int()
	}

	randNum1 := func() int {
		return rand.IntN(1000)
	}

	for v := range take(done, repeatFn(done, randNum), 5) {
		fmt.Println("获取的随机数", v)
	}

	for v := range take(done, primeFinder(done, repeatFn(done, randNum1)), 10) {
		fmt.Println("获取的素数", v)
	}

	numCPU := runtime.NumCPU()
	primeArr := make([]<-chan int, numCPU)
	for i := range numCPU {
		primeArr[i] = primeFinder(done, repeatFn(done, randNum1))
	}

	for v := range take(done, fanIn(done, primeArr...), 10) {
		fmt.Println("fan-out获取的素数", v)
	}
}
