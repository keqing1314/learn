// chan 数据结构
package main

import (
	"fmt"
)

// channel 中文多翻译为管道和通道，在go中指代的就是
// 用于并发编程的一种数据结构，可以在协程和协程之间进行数据交换或通信
// 是go语言贯彻CSP(通信顺序进程)思想的典型代表
// CSP思想的核心就是进程之间通过消息来进行数据交换
// 对应的，通过channel我们可以很轻松地在协程之间通信
func ChanDemo1() {
	ch := make(chan int)
	go func() {
		ch <- 10
	}()
	v, ok := <-ch
	if ok {
		fmt.Println("收到数据", v)
	}
	// 上述示例中，就是一个简单的创建通信管道
	// 一个协程向管道中写数据，另一个协程向管道中读取数据
	// 除了用于协程间通信，协程间同步也是很常见的
}

// 结构
// channel管道在运行时对应的表示是runtime.hchan结构体
// 它所包含的字段并不多，如下：
// type hchan struct {
// 	qcount   uint           // total data in the queue
// 	dataqsiz uint           // size of the circular queue
// 	buf      unsafe.Pointer // points to an array of dataqsiz elements
// 	elemsize uint16
// 	closed   uint32
// 	elemtype *_type // element type
// 	sendx    uint   // send index
// 	recvx    uint   // receive index
// 	recvq    waitq  // list of recv waiters
// 	sendq    waitq  // list of send waiters

// 	lock mutex
// }
// qcount 表示总数据数
// dataqsiz 环形队列大小
// buf 指向大小为dataqsiz数组(环形队列)的指针
// closed channel是否关闭
// sendx， recvx 表示发送和接受的索引
// sendq， recvq 表示发送和接受的协程链表，其元素组成是runtime.sudog
//【注意】当对channel使用len和cap函数时，
// 返回的实际上是它的hchan.qcount和hchan.dataqsiz字段
//【提问】环形队列指的是缓冲区嘛？
// 是的，这个环形队列就是用来作为channel的缓冲区使用的

// 创建
// 如果你想创建的时可以使用的管道，那么就只有make创建
var _ = make(chan int, 10) // 创建一个缓冲区大小位10存储int的管道
// 编译器会将其翻译成对runtime.makechan函数的调用
// 由它来负责管道的实际创建，它的代码如下所示
// func makechan(t *chantype, size int) *hchan {
//   elem := t.Elem
//   mem, overflow := math.MulUintptr(elem.Size_, uintptr(size))
//   var c *hchan
//   switch {
//   case mem == 0:
//     c = (*hchan)(mallocgc(hchanSize, nil, true))
//     c.buf = c.raceaddr()
//   case elem.PtrBytes == 0:
//     c = (*hchan)(mallocgc(hchanSize+mem, nil, true))
//     c.buf = add(unsafe.Pointer(c), hchanSize)
//   default:
//     c = new(hchan)
//     c.buf = mallocgc(mem, elem, true)
//   }

//   c.elemsize = uint16(elem.Size_)
//   c.elemtype = elem
//   c.dataqsiz = uint(size)

//   return c
// }
// 上面的逻辑很清晰
// 主要是在给管道分配内存，它首先会根据传入的size和元素类型elem.size
// 来计算预计的内存大小，然后分为三种情况来处理
// 1、size是0，只分配hchanSize
// 2、元素不包含指针，则分配对饮内存大小的空间，并且环形队列的内存与管道内存是连续的
// 3、元素包含指针，管道和环形队列的内存单独分配

// 如果唤醒队列中存放的是指针元素的话，因为它们引用了外部的元素
// GC在标记-清除阶段就可能会扫描这些指针
// 当存放的是非指针元素时分配在连续内存上就避免了不必要的扫描
// 内存分配完毕后，最后在更新其它的一些记录信息的字段

// 另外就是，当管道的容量是64位整数的时候，会使用
// runtime.makechan64函数来进行创建，它的本质上也是对
// runtime.makechan的调用，只是多做了一个范围溢出检查
// 也只是针对32位平台进行检查。
// func makechan64(t *chantype, size int64) *hchan {
//   if int64(int(size)) != size {
//     panic(plainError("makechan: size out of range"))
//   }

//   return makechan(t, int(size))
// }
// 一般来说size都不要超过math.MaxInt32

// 发送
// 向管道发送数据时，我们会将要发送的数据置于箭头右方
func ChanDemo2() {
	ch := make(chan string, 10)
	ch <- "刻晴"
	// 向ch管道中写入字符串刻晴
	ch1 := make(chan any, 10)
	ch1 <- 10
	ch1 <- "刻晴"
	ch1 <- []int{100}
	close(ch1)
	for v := range ch1 {
		fmt.Println(v)
	}
	// 虽然可以像ch1这样使用，但是不建议，最好具体的类型而不是any
	// 注意channel是资源，创建了不使用了就要关闭释放资源
	// 不然一个协程发送数据，一个协程读取数据
	// 发送数据的协程都发送完了，不发送了
	// 接受数据的还在接受，就会出现出现死锁
	// 保持一个原则，谁创建谁关闭
}

// 编译器会将器翻译成runtime.chansend1,真正负责发送数据的是
// runtime.chansend函数，chansend1会向其传递elem指针
// 它指向发送元素的指针
// 结构大致如下：
// entry point for c <- x from compiled code.
// func chansend1(c *hchan, elem unsafe.Pointer) {
//   chansend(c, elem, true, getcallerpc())
// }
// 它首先会检查管道是否为nil，block表示当前的发送操作是否是阻塞的
// 如果阻塞发送且管道是nil则之际崩溃。在非阻塞的发送情况下，会在不加锁的情况下
// 判断管道是否满了，如果满了就直接返回
// func chansend(c *hchan, ep unsafe.Pointer, block bool, callerpc uintptr) bool {
//     if c == nil {
//         if !block {
//             return false
//         }
//         gopark(nil, nil, waitReasonChanSendNilChan, traceBlockForever, 2)
//         throw("unreachable")
//     }

//     if !block && c.closed == 0 && full(c) {
//     return false
//   }
//     ...
// }
// 随后才开始加锁，并检测管道是否关闭，如果已经关闭了就会panic
// func chansend(c *hchan, ep unsafe.Pointer, block bool, callerpc uintptr) bool {
//     lock(&c.lock)

//     if c.closed != 0 {
//         unlock(&c.lock)
//         panic(plainError("send on closed channel"))
//     }
//     ...
// }
// 在之后从recvq队列中出队一个sudog，然后由runtime.send函数进行发送
// if sg := c.recvq.dequeue(); sg != nil {
//     send(c, sg, ep, func() { unlock(&c.lock) }, 3)
//     return true
// }
// send函数内容如下
// 它会更新recvx和sendx，
// 然后runtime.memmove函数将通信数据的内存直接复制到接受党协程的目标元素地址上
// 然后使用runtime.goready函数使接收方协程变为_Grunnable状态
// 以便重新参与调度
// func send(c *hchan, sg *sudog, ep unsafe.Pointer, unlockf func(), skip int) {
//     c.recvx++
//     if c.recvx == c.dataqsiz {
//         c.recvx = 0
//     }
//     c.sendx = c.recvx // c.sendx = (c.sendx+1) % c.dataqsiz
//     if sg.elem != nil {
//        sendDirect(c.elemtype, sg, ep)
//        sg.elem = nil
//     }
//     gp := sg.g
//     unlockf()
//     gp.param = unsafe.Pointer(sg)
//     sg.success = true
//     goready(gp, skip+1)
// }

// func sendDirect(t *_type, sg *sudog, src unsafe.Pointer) {
//   dst := sg.elem
//   memmove(dst, src, t.Size_)
// }
// 在上面的这个过程中，应为可以找到等待接收的协程
// 所以数据就直接发送给了接收方
// 并没有存在在环形队列中，倘若没有可用的接受方协程且容量足够
// 就会将其放入环形队列缓冲区中，然后直接返回
// func chansend(c *hchan, ep unsafe.Pointer, block bool, callerpc uintptr) bool {
//   ...
//   if c.qcount < c.dataqsiz {
//     qp := chanbuf(c, c.sendx)
//     typedmemmove(c.elemtype, qp, ep)
//     c.sendx++
//     if c.sendx == c.dataqsiz {
//       c.sendx = 0
//     }
//     c.qcount++
//     unlock(&c.lock)
//     return true
//   }
//     ...
// }
// 倘若是缓冲区已经满了，如果是在非阻塞发送的情况下会直接返回
// if !block {
//     unlock(&c.lock)
//     return false
// }
//【注意】这里的非阻塞发送和阻塞发送指的是在select中向管道发送数据，有没有default的区别
// 本身channel只有阻塞语义，发送操作没有阻塞一说
// 如果是阻塞发送，则会进入下面的代码流程
// func chansend(c *hchan, ep unsafe.Pointer, block bool, callerpc uintptr) bool {
//   ...
//     gp := getg()
//     mysg := acquireSudog()
//     mysg.releasetime = 0
//     mysg.elem = ep
//     mysg.waitlink = nil
//     mysg.g = gp
//     mysg.isSelect = false
//     mysg.c = c
//     gp.waiting = mysg
//     gp.param = nil
//     c.sendq.enqueue(mysg)
//     gp.parkingOnChan.Store(true)
//     gopark(chanparkcommit, unsafe.Pointer(&c.lock), waitReasonChanSend, traceBlockChanSend, 2)

//     KeepAlive(ep)
//     ...
// }
// 首先它会将当前的协程构造成sudog并加入hchans.sendq等待发送协程队列
// 然后由runtime.gopark使当前协程阻塞，变为_Gwaitting状态直到再次被接收方唤醒
// 并且在会通过runtime.KeepAlive对要发送的数据进行保活来确保接受方
// 成功复制。当被唤醒后就会进入接下来的收尾流程
// func chansend(c *hchan, ep unsafe.Pointer, block bool, callerpc uintptr) bool {
//   ...
//     gp.waiting = nil
//     gp.activeStackChans = false
//     closed := !mysg.success
//     gp.param = nil
//     mysg.c = nil
//     if closed {
//     if c.closed == 0 {
//       throw("chansend: spurious wakeup")
//     }
//     panic(plainError("send on closed channel"))
//   }
//     releaseSudog(mysg)
//     return true
// }
// 可以看到的是对于管道发送数据而言总共有下面几种情况
// 1、管道为nil，程序崩溃
// 2、管道已关闭，发生panic
// 3、revq队列不为空，直接发送给接受方
// 4、没有协程等待，加入缓冲区
// 5、缓冲区满了，发送协程进入阻塞状态，等待其他协程接收数据

// 接受
// 在go中接受的语法存在两种
// v := <-ch 直接读取
// v,ok := <-ch 带有bool值的
// 上面两种语法会被编译器翻译成runtime.chanrecv1和runtime.chanrecv1调用
// 不过它们实际上只是对runtime.chanrecv的调用。
// 接收的逻辑开头部分与发送逻辑类似，都会先对管道判空
// func chanrecv(c *hchan, ep unsafe.Pointer, block bool) (selected, received bool) {
//   if c == nil {
//     if !block {
//       return
//     }
//     gopark(nil, nil, waitReasonChanReceiveNilChan, traceBlockForever, 2)
//     throw("unreachable")
//   }
//   ...
// }
// 然后在非阻塞读取情况下，不加锁判断管道是否为空
// 如果管道未关闭就直接返回，管道已关闭则清空接受元素的内存
// func chanrecv(c *hchan, ep unsafe.Pointer, block bool) (selected, received bool) {
//   ...
//     if !block && empty(c) {
//         if atomic.Load(&c.closed) == 0 {
//             return
//         }
//         if empty(c) {
//             if ep != nil {
//                 typedmemclr(c.elemtype, ep)
//             }
//             return true, false
//         }
//   }
//   ...
// }
// 然后加锁访问hchan.sendq队列，通过下面if c.closed != 0 这个分支
// 可以看到，即便管道已经关闭了，但如果管道中还有元素存在，并不会直接返回
// 依然会往下执行消费元素代码，这也是为什么管道关闭后任然允许读取的原因
// func chanrecv(c *hchan, ep unsafe.Pointer, block bool) (selected, received bool) {
//   ...
//     if c.closed != 0 {
//         if c.qcount == 0 {
//             unlock(&c.lock)
//             if ep != nil {
//                 typedmemclr(c.elemtype, ep)
//             }
//             return true, false
//         }
//     } else {
//         if sg := c.sendq.dequeue(); sg != nil {
//             recv(c, sg, ep, func() { unlock(&c.lock) }, 3)
//             return true, true
//         }
//     }
//   ...
// }
// 如果管道没有关闭，结汇查看sendq队列是否由协程正在等待发送
// 是的话就由runtime.recv来处理该发送方协程
// func recv(c *hchan, sg *sudog, ep unsafe.Pointer, unlockf func(), skip int) {
//   if c.dataqsiz == 0 {
//     if ep != nil {
//       recvDirect(c.elemtype, sg, ep)
//     }
//   } else {
//     qp := chanbuf(c, c.recvx)
//     // copy data from queue to receiver
//     if ep != nil {
//       typedmemmove(c.elemtype, ep, qp)
//     }
//     // copy data from sender to queue
//     typedmemmove(c.elemtype, qp, sg.elem)
//     c.recvx++
//     if c.recvx == c.dataqsiz {
//       c.recvx = 0
//     }
//     c.sendx = c.recvx // c.sendx = (c.sendx+1) % c.dataqsiz
//   }
//   sg.elem = nil
//   gp := sg.g
//   unlockf()
//   gp.param = unsafe.Pointer(sg)
//   sg.success = true
//   goready(gp, skip+1)
// }

func main() {
	fmt.Println("channel数据结构记录")
	// ChanDemo2()
	// ch := make(chan int, 1)
	// close(ch)
	// ch <- 1
	var ch chan int
	close(ch)
}
