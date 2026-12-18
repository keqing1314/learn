package main

import (
	"fmt"
	"learn/package/package1"
	"learn/package/package2"
)

func init() {
	fmt.Println("main函数初始化1")
}

func init() {
	fmt.Println("main函数初始化2")
}

func init() {
	fmt.Println("main函数初始化3")
}

func main() {
	_ = package1.Value
	_ = package2.Value
	// package2初始化
	// package1初始化
	// main函数初始化1
	// main函数初始化2
	// main函数初始化3
	// 以上是打印输出的结果
	// 依赖关系是这样：
	// main -> package1 -> package2
	// main依赖package1，而package1依赖packge2
	// 发现先初始化依赖的init
	// 所以先是package2中的初始化
	// 然后是package1中的初始化
	// 最后是main中的初始化
	// main中我写了三个初始化
	// 会按照从上到下的先后顺序执行

	// init初始话可以有多个，会先执行依赖的init
}
