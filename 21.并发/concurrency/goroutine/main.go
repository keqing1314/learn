package main

import (
	"fmt"
	"sync"
)

// 协程是go用来并发编程的
// 使用go 关键字就可创建一个协程，注意不能更有返回值的内置函数，
// 如有需要就用匿名函数包装

// main方法是go的程序入口，会创建一个主协程
// 其他的协程都是这个协程子协程
// 如果没有同步机制，那么主协程不会等待子协程
// func main() {
// 	go goroutineFn()
// 	fmt.Println("主协程退出")
// }

// func goroutineFn() {
// 	fmt.Println("我是子协程")
// }

// 你会发现在上述例子中，每次都是主协程退出打印
// 因为主协程一旦推出，子协程就不会执行了
// 通常会使用sync中的WaitGroup来实现一个协程等待多个协程执行完毕的操作

func main() {
	// 我将上面的例子调整下
	// 添加WaitGroup
	var wg sync.WaitGroup
	wg.Go(func() {
		goroutineFn()
	})

	wg.Wait()

	fmt.Println("主协程退出")
}

func goroutineFn() {
	fmt.Println("我是子协程")
}

// 调整的例子中会输出
// 我是子协程
// 主协程退出
// 因为主协程等待了子协程执行完毕
