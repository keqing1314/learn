// slice 数据结构
package main

import (
	"fmt"
	"unsafe"
)

// 切片是go中使用最多的数据结构之一
// 它是对数组的封装，提供了动态扩容的能力
// 本质底层就是一个数组
// 切片的结构体如下：
type slice struct {
	array unsafe.Pointer // 指向底层数组的指针
	len   int            // 切片的长度
	cap   int            // 切片的容量
}

// 这个结构体只有三个字段，算是很简单的那种了
// array指向底层数组的指针
// len表示切片的长度
// cap表示切片的容量
// 切片是引用类型，它的零值是nil

// 你会发现切片的底层是一个数组，而且是多个切片指向同一个数组
// 那么不同的切片修改会影响底层数组，也会影响其他切片的值
// 例如
func SliceDemo1() {
	array := [...]int{1, 2, 3, 4, 5}
	s1 := array[1:4]
	s2 := array[:]
	s1[0] = 10
	s2[1] = 20
	fmt.Println(s1)
	fmt.Println(s2)
	// 输出结果为
	// [20 3 4]
	// [1 20 3 4 5]
	// 可以看到s1和s2都指向了同一个底层数组
	// 而且这两个切片有相交的部分
	// 所以修改s1的第一个元素就会影响s2的第二个元素

	// 上面直接在数组上切割时创建切片的一种方式
	// 还可以在切片上切割创建新的切片
	s3 := s2[1:3]
	fmt.Println(s3)
	// 还可以使用make内置函数创建
	s4 := make([]int, 0, 5)
	fmt.Println(s4)
	// 另外像是字面量，声明不赋值也可以创建切片，不一一举例
}

// 接下来我来详细说说如何创建的
// 在运行时，使用make函数创建切片时，底层使用
// runtime.makeslice函数创建切片
// 函数签名如下：
// func makeslice(et *_type, len, cap int) unsafe.Pointer
// 接受类型，长度和容量，完成后会返回一个unsafe.Pointer指针，
// 指向切片的底层数组
// 大致的逻辑如下：
// func makeslice(et *_type, len, cap int) unsafe.Pointer {
//     // 计算需要的总内存，如果太大会导致数值溢出
//     // mem = sizeof(et) * cap
//   mem, overflow := math.MulUintptr(et.Size_, uintptr(cap))
//   if overflow || mem > maxAlloc || len < 0 || len > cap {
//         // mem = sizeof(et) * len
//     mem, overflow := math.MulUintptr(et.Size_, uintptr(len))
//     if overflow || mem > maxAlloc || len < 0 {
//       panicmakeslicelen()
//     }
//     panicmakeslicecap()
//   }

//     // 没问题的话就分配内存
//   return mallocgc(mem, et, true)
// }
// 逻辑不复杂，就是在做两件事
// 计算需要的内存大小，判断是否溢出
// 然后分配内存，返回指针
// 如果有问题就会触发panic，抛出异常

// 如果计算的内存大于32KB，就会分配堆上
// 完事之后就会返回一个指向底层的指针
// 构建runtime.slice结构体，返回给调用者
// 构建结构体的工作时在编译期间完成的，运行时的makeslice只负责分配内存和返回指针

// 访问
// 访问切片就跟访问数组一样使用下标索引
// elem := slice[index]
// 切片的访问在编译期间就完成了
// 实际上就是通过【移动指针操作】来访问对应下标元素的

// 写入
func SliceDemo2() {
	// 修改
	s := make([]int, 5, 10)
	s[0] = 5
	fmt.Println(s)

	// 添加
	s = append(s, 1, 2, 3)
	fmt.Println(s)
	// 这里的append函数是内置函数，底层调用了runtime.growslice函数
}

// 扩容
// 当切片的容量不够时，就会触发扩容
// 扩容的逻辑在runtime.growslice函数中
// 这个函数的签名如下：
// func growslice(et *_type, old slice, cap int) slice
// 接受类型，旧的切片和新的容量，返回新的切片
// oldLen := newLen - num
// if newLen < 0 {
//     panic(errorString("growslice: len out of range"))
// }

// if et.Size_ == 0 {
//     return slice{unsafe.Pointer(&zerobase), newLen, newLen}
// }

// newcap := oldCap
// // 双倍容量
// doublecap := newcap + newcap
//
//	if newLen > doublecap {
//	    newcap = newLen
//	} else {
//
//	    const threshold = 256
//	    if oldCap < threshold {
//	        newcap = doublecap
//	    } else {
//	        for 0 < newcap && newcap < newLen {
//	            // newcap += 0.25 * newcap + 192
//	            newcap += (newcap + 3*threshold) / 4
//	        }
//	        // 数值溢出了
//	        if newcap <= 0 {
//	            newcap = newLen
//	        }
//	    }
//	}
// 由上面的代码可知，对于容量小于 256 的切片，
// 容量增长一倍，而容量大于等于 256 的切片，
// 则至少会是原容量的 1.25 倍，当前切片较小时，
// 每次都直接增大一倍，可以避免频繁的扩容，
// 当切片较大时，扩容的倍率就会减小，
// 避免申请过多的内存而造成浪费。
//【注意】
// 切片扩容存在变化，在 go1.17 版本中，
// 容量大于等于 1024 的切片，切片扩容的倍率会减小到 1.125 倍，
// 小于 1024 的切片，扩容2倍，
// 这是以前版本的扩容机制，存在一些问题，
// 主要是倍率突然骤减，在一定的区间可能出现频繁扩容
// 现在的机制是一个平滑的增长曲线，避免了频繁扩容的问题
// 其实在前的的切片记录中也相对详细的描述了切片
// 这里主要是展示上述的扩容机制的实现和变化

func main() {
	// SliceDemo1()
	SliceDemo2()
	Demo3()
}

func Demo3() {
	s := make([]int, 257)
	fmt.Println(len(s), cap(s)) // 257 257
	s = append(s, 1)
	fmt.Println(len(s), cap(s)) // 258 608
	// 你会发现最终扩容的容量是608，
	// 但是前面不是说扩容的公式在大于256的时候使用
	// newCap = oleCap + (oldCap + 256*3)/4
	// newCap  = oldCap + (oldCap + 768)>>2
	// 这个计算结果应该是513吧，不会是608吧
	// 这个是内存的size class对齐导致的，计算的大小不会直接分配
	// 而是有一个size class的对齐，513x8最终会配合在size Class的区间会向上取整
	// 然后再除8最后结果就是最终扩容容量
	// 补充：
	// 如果直接按照newCap += (newCap + 768) >> 2计算的结果扩容就会出现
	// 大量难以复用的，不连续的内存块，而size class机制就是为了解决这个问题
	// 所以切片的扩容机制再1.18后应该这样解释
	// go1.18之前就是切片容量小于1024，扩容两倍，大于1024之后就扩容1.25倍
	// 之后的版本带来了变化
	// 容量小于等于256，直接扩容2倍，
	// 如果容量超过256，就会触发newCap += (newCap + 768) >> 2
	// 但是这个不是最终结果，还有经过size class对齐后才是最终扩容的容量
	str := "hello 我的挚爱"
	for _, s := range str {
		fmt.Println(string(s))
	}

	p1 := p{"keqing", 24}
	fmt.Printf("%v\n", p1)
	fmt.Printf("%+v\n", p1)
	fmt.Printf("%#v\n", p1)
	// {keqing 24}
	// {name:keqing age:24}
	// main.p{name:"keqing", age:24}
	fmt.Println(unsafe.Sizeof(struct{}{}))

	s1 := make([]int, 0, 10)
	s1 = append(s1, 1, 2)
	fmt.Println(s1)
	actionFn := func(slice []int) {
		slice = append(slice, 10, 1, 2)
		slice[0] = 0
		fmt.Println(slice)
	}
	actionFn(s1)
	fmt.Println(s1)

	var ss []int
	fmt.Println(len(ss))

}

type p struct {
	name string
	age  int
}

func (p p) String() string {
	fmt.Printf("%#v\n", p)
	return p.name
}
