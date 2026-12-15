// go defer 记录
package main

import (
	"fmt"
	"os"
	"unsafe"
)

// defer在go的日常开发中是一个出现频率较高的词汇
// 它会以先进后出的方式执行defer关联的函数
// 很多时候我们利用这种机制来精心资源的释放和关闭
func CloseFileDemo() {
	// 例如在打开一个文件后，通常结合defer来关闭
	file, err := os.OpenFile("刻晴.txt", os.O_APPEND|os.O_CREATE|os.O_RDWR, 0666)
	if err != nil {
		fmt.Println("打开文件错误", err)
		return
	}
	defer file.Close() // 延迟关闭
	// 后面是其他相关逻辑
}

// defer 简单理解就是一个延迟调用
// 同一个代码块中，先注册的后被调用，看起来和栈的结构类似
// 很好理解吧，那么来深入理解下背后的设计，看看官方是如何设计这种数据结构的

// defer的结构体是runtime._defer结构体
// 它的结构体我放在示例函数中，避免发生冲突
func DeferStructDemo() {
	type _defer struct {
		started   bool
		heap      bool
		openDefer bool
		sp        uintptr // sp at time of defer
		pc        uintptr // pc at time of defer
		fn        func()  // can be nil for open-coded defers
		//_panic    *_panic        // panic that is running defer
		link    *_defer        // next defer on G; can point to either heap or stack!
		fd      unsafe.Pointer // funcdata for the function associated with the frame
		varp    uintptr        // value of varp for the stack frame
		framepc uintptr
	}
	// 上面的报错不用管，这里是从源代码赋值过来的
	// 直观的看到这个结构体的设计不复杂的（相对而言）
	// fn 就是延迟执行的函数
	// link 表示下一个链接的函数
	// sp 和 pc 记录了调用方的函数信息，用于判断defer属于那个函数
	// defer在运行时是链表的形式存在，采用的是头插法
	// 所以后注册关联的函数先执行
	// 而这个链表在协程G上面，所以与协程是直接关联的
	type g struct {
		// ...
		//_panic *_panic // innermost panic - offset known to liblink
		_defer *_defer // innermost defer
		// ...
	}
	// 截取了g的一部分结构体
}

// 具体的分配逻辑相对复杂
// 官方对于分配做了很多优化，最初的性能不是很好
// 有堆分配，栈分配两种不同的处理逻辑
// 感兴趣自行了解
// 还有执行优化，open-coded开发编码

// 开放编码
// defer的使用并非毫无成本，虽然在语法上很简单，不过由于不是直接调用函数
// 中间调用就存在性能损耗，故此官方才设计了open-coded来优化这个问题
// 就是将defer的代码展开到当前函数代码中，就像是函数内联
// 当然存在限制条件：

// 1、函数中的defer语句不能超过8个，就是最多7个
// 2、defer与return两者的乘积不能超过15个
// 3、defer不能出现在循环中
// 4、未禁用编译优化
// 5、没有手动调用os.Exit()
// 6、不要从堆上复制参数

func main() {
	fmt.Println("defer相关记录")
	num := 10
	defer fmt.Println("第一个defer", num)
	defer func() {
		fmt.Println("第二个defer", num)
	}()
	num++
	defer fmt.Println("第三个defer", num)
	// defer相关记录
	// 第三个defer 11
	// 第二个defer 11
	// 第一个defer 10
	// 执行结果如上
	// 可以看见后注册的先执行
	// 由于是延迟调用，所以会预加载，然后延迟调用
	// 上面的例子就很形象了
	// 第一个defer打印num是10
	// 是因为这个defer注册的时候num就是10，最后只是延迟调用
	// 第三个defer打印的num是11
	// 使用为这个defer注册的时候就是11了
	// 至于第二个，由于只是闭包函数引用了外部变量num，所以会跟着变
	// 除了闭包函数之外，还有引用类型，像map slice之类的，还有指针类型

	res := deferRun()
	fmt.Println("最终结果是", res) // 2

	res1 := deferRun1()
	fmt.Println("最终结果是", res1) // 1

	res2 := deferRun2()
	fmt.Println("最终结果是", res2) // 1

	res3 := deferRun3()
	fmt.Println("最终结果是", res3) // 1
}

func deferRun() (res int) {
	num := 1

	defer func() {
		// fmt.Println(res) 1
		res++
	}()
	// fmt.Println(res) 0
	return num // 这里将res设置为1,然后执行defer延迟调用res在加一
}

// 这里可以这样理解，
// 返回值不是一个原子操作
// 第一步、设置返回值
// 第二步、执行defer语句
// 第三步、将返回值返回
// 上面的例子中就是 返回值设置为1,然后返回值++，最后返回返回值，就是2了
// 主要这里是具名返回

func deferRun1() int {
	num := 1

	defer func() {
		num++
	}()

	return num // 返回1
}

// 分析如下：
// 第一步返回值设置为1,执行defer语句num++,最后返回返回值
// 这里是匿名返回值，num++不是返回值++，所以结果就是1

func deferRun2() int {
	num := 1

	defer func() {
		num++
	}()

	return 1 // 返回1
}

func deferRun3() (res int) {
	num := 1

	defer func() {
		num++
	}()

	return num // 1
}

// 分析是一样的，设置返回值为1,再执行defer num++,最后返回返回值1

// 总结上述代码示例，主要强调的是两个问题
// 1、defer定义的延迟调用函数的参数在定义时候就已经确定了（引用类型确定的是地址）
// 2、return操作不是原子性的（可以理解为三步）
//    设置返回值 -> 执行defer语句 -> 返回返回值（就是将结果返回）
