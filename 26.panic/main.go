// panic 相关记录
package main

import (
	"fmt"
	"unsafe"
)

// panic 是go的内置函数，当遇到不可恢复的错误时，程序就会抛出panic
// go中提供了recover，可以和panic结合使用，恢复程序，不让程序关闭
// 空指针，数组下标越界这些常见的错误就会触发panic
// 还可以手动触发，使用panic函数

func main() {
	// var a *int
	// *a = 1
	// panic: runtime error: invalid memory address or nil pointer dereference

	// var s []int
	// s[1] = 10
	// panic: runtime error: index out of range [1] with length 0

	// panic("手动触发panic")
	// 手动触发panic

	// 在一些情况下，panic是可以被捕获的，使用recover函数
	// 但是recover函数必须在defer中调用才有效果
	// 例如
	// defer func() {
	// 	if err := recover(); err != nil {
	// 		fmt.Println("捕获到panic", err)
	// 	}
	// }()

	// panic("手动触发panic")

	testFn1()
}

// 结构
// panic的结构体时runtime._panic，如下：
func PanicStructDemo() {
	type _panic struct {
		argp      unsafe.Pointer // pointer to arguments of deferred call run during panic; cannot move - known to liblink
		arg       any            // argument to panic
		link      *_panic        // link to earlier panic
		pc        uintptr        // where to return to in runtime if this panic is bypassed
		sp        unsafe.Pointer // where to return to in runtime if this panic is bypassed
		recovered bool           // whether this panic is over
		aborted   bool           // the panic was aborted
		goexit    bool
	}
	// 它的结构与defer类似，都是链表结构，link指向上一个panic
	// link指向下一个_panic结构，形成链表
	// pc和sp记录了调用panic的函数信息
	// argp和arg记录了panic的参数信息
	// aborted表示panic是否被中止，recovered表示panic是否被恢复

	// 无论时我们主动调用panic函数，还是系统出现panic错误
	// 都会创建一个_panic结构体，记录panic的相关信息
}

// 在出现panic的时候，通常为了程序的健壮性，我们会使用recover来恢复，打印错误提示
// 避免程序直接崩溃，通常情况我们对于panic的错误是不能容忍的，但是不能因为一个panic
// 没有恢复机制，导致整个程序崩溃，注意：recover只能在defer延迟调用使用
// panic存在传递机制，如果当前没有recover就会向上传递，直到有recover捕获
// 如果传递到最顶层也就是main都没有recove捕获，就会导致整个程序崩溃

func testFn1() {
	fmt.Println("testFn1的上半部分")
	testFn2()
	fmt.Println("testFn1的下半部分")
}

func testFn2() {
	fmt.Println("testFn2的上半部分")
	defer func() {
		if err := recover(); err != nil {
			fmt.Printf("触发recover: %v\n", err)
		}
	}()
	testFn3()
	fmt.Println("testFn2的下半部分")
}

func testFn3() {
	fmt.Println("testFn3的上半部分")
	ch := make(chan int)
	close(ch)
	ch <- 10
	fmt.Println("testFn3的下半部分")
}

// 最终运行结果如下
// testFn1的上半部分
// testFn2的上半部分
// testFn3的上半部分
// 触发recover: send on closed channel
// testFn1的下半部分
// 可以看到在testFn3中因为向关闭的管道写入数据导致触发的panic
// 但是testFn3中没有recover处理，就会向上传递到testFn2
// testFn2中捕获了错误，打印输出，panic之后的逻辑就不会执行了
// testFn2中recover恢复了，所以testFn1后面的逻辑会正常执行
