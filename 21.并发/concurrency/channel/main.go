package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

func main() {
	// 声明channel的方式，有如下两种
	// 但是注意的是只声明不初始化就有问题，读写nil管道都会造成死锁
	var ch1 chan int
	var ch2 [2]chan int
	fmt.Println(cap(ch1), cap(ch2)) // 0 2

	// 初始化的方式只有一种，就是通过make内置函数
	ch3 := make(chan int)
	ch4 := make(chan int, 2)
	fmt.Println(cap(ch3), cap(ch4)) // 0 2

	// 这里补充了一个我之前没有注意的知识点
	// 声明channel的方式有两种，有缓冲区和没有，不过都是无效用法，除非你想死锁

	// channel也就是管道（通道）是用来践行CSP，消息顺序进程理论的实践，协程与协程之间
	// 通过建立管道进行通信数据交换，这个管道可以是双向的也可以单向的，建议是单向

	// 管道可以用来处理协程之间同步问题，也可以用来实现流水线

	// 这里实现意见简单的流水线模式
	s := []int{1, 2, 4, 5, 6}
	// 我要对s里面的数据平方后再加+1，这种数据拼装就可以使用管道实现
	toStream := func(s []int) <-chan int {
		res := make(chan int, len(s))
		for _, v := range s {
			res <- v
		}
		close(res)
		return res
	}

	sqStream := func(done <-chan struct{}, ch <-chan int) <-chan int {
		res := make(chan int)
		go func() {
			defer close(res)
			for v := range ch {
				select {
				case <-done:
					return
				case res <- v * v:
				}
			}
		}()
		return res
	}

	addStream := func(done <-chan struct{}, ch <-chan int, additive int) <-chan int {
		res := make(chan int)
		go func() {
			defer close(res)
			for v := range ch {
				select {
				case <-done:
					return
				case res <- v + additive:
				}
			}
		}()

		return res
	}

	multiplyStream := func(done <-chan struct{}, ch <-chan int, multiplier int) <-chan int {
		res := make(chan int)
		go func() {
			defer close(res)
			for v := range ch {
				select {
				case <-done:
					return
				case res <- v * multiplier:
				}
			}
		}()
		return res
	}

	toSlice := func(ch <-chan int) []int {
		res := make([]int, 0, len(s))
		for v := range ch {
			res = append(res, v)
		}
		return res
	}

	done := make(chan struct{})
	defer close(done)

	fmt.Printf("原切片:%v\n", s)
	fmt.Printf("新切片:%v\n", toSlice(addStream(done, sqStream(done, toStream(s)), 2)))
	// 原切片:[1 2 4 5 6]
	// 新切片:[2 5 17 26 37]
	// 这就是输出结果，如果我是先加，再平方呢，如果是普通写法就要再写一个函数了
	// 但是这里使用的流水线，调转下顺序就行了，有点像装饰器模式
	fmt.Printf("先加后平方:%v\n", toSlice(multiplyStream(done, sqStream(done, addStream(done, toStream(s), 3)), 5)))
	// 流水线模式很适配这种数据处理，这是channel的一种用法
	// 注意上述，创建了channel就要及时关闭，这是一种资源，而且这里使用for range
	// 如果不及时关闭管道，就会一直读取，直到空缓冲区管道就会死锁
	// 而且这里使用的单向管道，这样限制可以避免不必要的并发问题

	// channel的另一种常见的用法就是使用，并发编程中数据同步
	// 常见就是生产者-消费者模型
	ch := make(chan int)

	pfn := func() {
		for _, v := range []int{1, 2, 3, 4, 5, 6} {
			fmt.Printf("这里生产数据:%d\n", v)
			ch <- v
			time.Sleep(time.Millisecond * 100)
		}
		close(ch)
	}

	cfn := func() {
		for v := range ch {
			fmt.Printf("这里消费数据:%d\n", v)
			time.Sleep(time.Millisecond * 10)
		}
	}

	var wg sync.WaitGroup

	wg.Go(func() {
		pfn()
	})

	wg.Go(func() {
		cfn()
	})

	wg.Wait()
	// 这就是上面两个协程键通信的结果
	// 这里生产数据:1
	// 这里消费数据:1
	// 这里生产数据:2
	// 这里消费数据:2
	// 这里生产数据:4
	// 这里消费数据:4
	// 这里生产数据:5
	// 这里消费数据:5
	// 这里生产数据:6
	// 这里消费数据:6
	// 因为是使用的是无缓冲通道，一个协程写，就要有另一个协程读
	// 两个协程对数据的操作看起来是同步的
	// 由于channel的特性，这里没有出现并发安全问题
	// 两个协程之间没有通过共享内存的方式传递数据，而是通过建立一个管道进行数据传递

	// go中存在一个重要的思想就是：不通过共享内存来通信，相反的应该通过通信来共享内存
	// 这是CSP理论的实践应用，也是go并发逻辑和其他语言的一个重大的区别

	// 上面举了两个例子一个是有缓冲区的，另一个是无缓冲区的
	// 这两者有什么区别
	// 无缓冲管道通信是同步的，而且是读写协程不能是一个协程，要分开
	// 有缓冲管道通信可以是异步的，如果当前写的时候没有协程来读取，就会将数据放到缓冲区中
	// 协程来了直接从缓冲区拉数据，如果有协程在读就会直接给那个协程数据
	// 如果缓冲区满了，就会阻塞发送者

	// channel 还有种有趣的用法就是模拟互斥锁
	lock := make(chan struct{}, 1)

	count := 0

	add := func() {
		lock <- struct{}{}
		count++
		<-lock
	}

	sub := func() {
		lock <- struct{}{}
		count--
		<-lock
	}

	wg.Go(func() {
		for range 10 {
			add()
		}
	})

	wg.Go(func() {
		for range 9 {
			sub()
		}
	})

	wg.Wait()

	fmt.Printf("最终结果:%d\n", count)
	// 虽然这种方式是多次一举，但是这个正好理解缓冲区
	// 向缓冲区已满的管道写入数据，会阻塞
	// 这里存在多两个协程对count进行加减
	// 一个协程操作的时候，另一个协程就会阻塞，就不会出现并发竞争的情况
	// 这个例子加深了对管道阻塞的情况

	// 除了这里模拟互斥锁，这种模式再开发中也比较常见，常用来关闭服务处理
	// 通过一个读取空缓冲区的管道阻塞的方式，来实现阻塞主协程
	// 直到收到这几种系统调用的信号，向管道中写数据，不再阻塞，执行后面的关闭逻辑
	fmt.Println("主协程阻塞")
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	fmt.Println("收到关闭请求，正在关闭服务...")
	// 后面执行关闭服务逻辑

	// 还有超时机制处理，请求limit限制...等方式，这里不再详细概述了

	// 总结下管道处理的几个注意点：
	// panic以下情况操作管道会panic:
	// 1、关闭已关闭的管道
	// 2、关闭nil(声明未初始化)管道
	// 3、向已经关闭的管道写入数据
	// 阻塞死锁以下情况操作管道会阻塞甚至引发死锁:
	// 1、无缓冲管道同一个协程同步读写会死锁
	// 2、向缓冲区已满的管道写入数据会阻塞
	// 3、向缓冲区为空的管道读取数据会阻塞
	// 4、读写nil管道都会阻塞导致死锁
}
