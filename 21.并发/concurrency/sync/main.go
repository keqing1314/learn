package main

import (
	"fmt"
	"math/rand"
	"sync"
	"sync/atomic"
	"time"
)

func main() {
	waitGroupFn()
	onceFn()
	lockFn()
	// deadlockFn()
	// deadlockFn1()
	atomicDemo()
	poolDemo()
}

// 这个函数用来示例sync.WaitGroup的用法
func waitGroupFn() {
	// WaitGroup是用来实现一个协程等待多个协程的一个并发原语
	// 目前的版本提供了4个方法
	// Done Add Wait Go
	// 内部结构体维护了一个计数器
	// Done就是计数器减一，Add就是计数器加，Wait就是等待如果计数器不会0 就会阻塞线程
	// Go就是一个函数回调方法，内部封装了一个Add 和Done，这是后来新增的

	var wg sync.WaitGroup

	fn := func() {
		defer wg.Done() // 计数器减1
		fmt.Println("我是子协程执行逻辑")
	}

	wg.Add(1) // 计数器添加1
	go fn()

	for range 10 {
		wg.Go(func() {
			fmt.Println("我是go执行的子协程")
		})
	}

	wg.Wait() // 等待
	fmt.Println("waitGroupFn执行协程")
}

type Config struct{}

var (
	instance *Config
	once     sync.Once
)

// 这个函数用来展示sync.Once的用法
func onceFn() {
	// 在项目开发中，很多情况很多逻辑只需要执行一次
	// 尤其是项目工程里面的配置文件加载，我们只需要加载一次
	// 将其保存在内存中，下次使用直接从内存中那就行了，
	// 如果熟悉java的朋友，这个就是java中单例模式，通过双重锁检定就可以在多线程下并发安全
	// go中如何处理呢，sync.Once就是处理这个的

	initConfig := func() *Config {
		if instance == nil {
			once.Do(func() {
				instance = &Config{}
			})
		}
		return instance
	}

	initConfig() // 执行初始化函数
	// 这里再并发情况下也只会初始化一次配置

}

var (
	count  int
	lock   sync.Mutex
	rwlock sync.RWMutex
)

// 这个函数是用来展示sync.Mutex和sync.RWMutex
func lockFn() {
	var wg sync.WaitGroup
	mutexFn := func() {
		add := func() {
			lock.Lock()
			defer lock.Unlock()
			count++
		}

		for range 10000 {
			wg.Go(add)
		}

		wg.Wait()
		fmt.Println(count, count == 10000)
	}

	mutexFn()

	// 还有种读写锁，适用于读多写少的情况
	// 读读不互斥，读写互斥
	num := 0

	rwmeutxFn := func() {
		writeFn := func() {
			rwlock.Lock()
			defer rwlock.Unlock()
			num += rand.Intn(10)
			fmt.Println("写入数据", num)
		}

		readFn := func() {
			rwlock.RLock()
			defer rwlock.RUnlock()
			fmt.Println("读取数据", num)
		}

		for range 10 {
			wg.Go(writeFn)
		}

		for range 1000 {
			wg.Go(readFn)
		}

		wg.Wait()
	}

	rwmeutxFn()
}

func deadlockFn() {
	// 说到锁了，那么就会说到死锁问题
	// 简单说就是两个或以上的像协程对同一个资源互相争夺，互相等待状态
	fn := func(lock sync.Mutex) {
		lock.Unlock()
		defer lock.Unlock()
		fmt.Println("内部操作")
	}

	var lock sync.Mutex
	defer lock.Unlock()
	fn(lock)
	// fatal error: sync: unlock of unlocked mutex

	// goroutine 1 [running]:
	// internal/sync.fatal({0x7ff76498dc93?, 0x1?})
	//         C:/Program Files/Go/src/runtime/panic.go:1205 +0x18
	// internal/sync.(*Mutex).unlockSlow(0x1fde6621e808, 0xffffffff)
	//         C:/Program Files/Go/src/internal/sync/mutex.go:204 +0x35
	// internal/sync.(*Mutex).Unlock(...)
	//         C:/Program Files/Go/src/internal/sync/mutex.go:198
	// sync.(*Mutex).Unlock(...)
	//         C:/Program Files/Go/src/sync/mutex.go:65
	// main.deadlockFn.func1({{}, {0x0, 0x0}})
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:136 +0x53
	// main.deadlockFn()
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:143 +0x62
	// main.main()
	//         D:/workspace/go/learn/21.并发/concurrency/sync/main.go:13 +0x1e
	// exit status 2
	// 这样就会触发死锁，复制锁的时候复制锁的状态，加锁和解锁不成对

}

func deadlockFn1() {
	var mu1, mu2 sync.Mutex
	var wg sync.WaitGroup
	// 这就是两个互相等待情况
	// 两个协程请求两个锁，互相请求对方持有的锁，形成互相等待的情况出现

	wg.Add(2)
	go func() {
		defer wg.Done()
		mu1.Lock()
		defer mu1.Unlock()
		fmt.Println("A")
		time.Sleep(time.Second)

		mu2.Lock()
		defer mu2.Unlock()
	}()

	go func() {
		defer wg.Done()
		mu2.Lock()
		defer mu2.Unlock()
		fmt.Println("B")
		time.Sleep(time.Second)

		mu1.Lock()
		defer mu1.Unlock()
	}()

	wg.Wait()

}

// 死锁发生的四个条件
// 相互排斥
// 等待条件
// 没有抢占
// 循环等待

// 对于map这种结构我们在开发中使用的较多
// 但是这不是一种并发安全的结构，并发读写会导致panic
// 如果想要实现并发安全可以使用前面提到的互斥锁和读写锁
// 下面我来实现下：
type safeMap[K comparable, V any] struct {
	lock sync.RWMutex
	data map[K]V
}

// 创建并发安全的Map，容量默认16
func NewSafeMap[K comparable, V any](key K, val V) *safeMap[K, V] {
	return &safeMap[K, V]{data: make(map[K]V, 16)}
}

// Store存储数据
func (m *safeMap[K, V]) Store(key K, val V) {
	m.lock.Lock()
	defer m.lock.Unlock()
	m.data[key] = val
}

// Load加载数据
func (m *safeMap[K, V]) Load(key K) (V, bool) {
	m.lock.RLock()
	defer m.lock.RUnlock()
	val, ok := m.data[key]
	return val, ok
}

// Reomve移除数据
func (m *safeMap[K, V]) Remove(key K) {
	m.lock.Lock()
	defer m.lock.Unlock()
	delete(m.data, key)
}

type kv[K comparable, V any] struct {
	key K
	val V
}

// Range遍历数据
// 先拷贝再遍历，避免出现问题
// 我这里的实现不考虑顺序只提供遍历操作，所以
// 可以拷贝成切片
func (m *safeMap[K, V]) Range(fn func(key K, val V)) {
	m.lock.RLock()
	snapshot := make([]kv[K, V], len(m.data))
	for k, v := range m.data {
		snapshot = append(snapshot, kv[K, V]{k, v})
	}
	m.lock.RUnlock()

	for _, v := range snapshot {
		key := v.key
		val := v.val
		fn(key, val)
	}
}

// 当然不像自己实现，也可以使用库提供的现成的实现
// sync.Map, 至少比我上面实现的要全面要更加安全，当让这是个人学习深度的限制
// 有的大佬设计的比官方的更加全面和适用
// 本质就是将共享资源保护起来保证，同一时刻只有一个协程能够访问该资源，典型的锁的使用场景

// 除了锁、channel还有种能够保证并安全的就是原子操作
// 这是一种通过底层硬件指令实现的并发安全机制，保证操作的原子性，也就是
// 要么执行，要么不执行，也能实现同一时刻一个协程访问该资源，其实本质上加锁的代码块
// 就是将改代码块变成了原子操作，不过实现的方式不一样，一个是在程序上实现的，一个是再底层硬件上实现的

func atomicDemo() {
	var wg sync.WaitGroup
	var count int32

	for range 10000 {
		wg.Go(func() {
			atomic.AddInt32(&count, 1)
		})
	}

	wg.Wait()
	fmt.Println("结果", count)
}

// 还有种sync.Pool，一个临时对象复用的结构体
// 有三个关键操作
// New创建对象 创建
// Get获取对象 获取
// Put放回对象 回收

type person struct {
	name string
	age  int
}

func poolDemo() {

	pool := sync.Pool{
		New: func() any {
			return &person{
				name: "刻晴",
				age:  23,
			}
		},
	}

	p1 := pool.Get().(*person)
	p1.name = "keqing"
	p1.age = 21
	fmt.Println(p1.name, p1.age)
	fmt.Printf("地址->%p\n", p1)

	pool.Put(p1)

	p2 := pool.Get().(*person)
	fmt.Println(p2.name, p2.age)
	fmt.Printf("地址->%p\n", p2)

}

// pool的使用场景是用来复用临时对象，避免重复创建对象，同时对象操作要快，不然下一个
// 使用时，还没回收就会导致创建新对象，会导致退化。GC压力也会增加
// 由于业务关系，尽管有这个结构体来处理，但是在我的开发种这个用的很少，几乎没有过
// 我很少遇到要创建大量重复临时对象的场景
