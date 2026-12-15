package main

import "fmt"

// 这里简单举一个接口的例子（这里指的接口都是普通接口）

// 定义一个手机接口
type Phone interface {
	Call()        // 打电话方法
	SendMessage() // 发短信方法
}

// 定义两个结构体类型

// xiaomi 手机
type Xiaomi struct {
	PhoneName string
	Price     float64
}

// 实现接口Phone
// 隐式实现接口，就是鸭子类型
// 当你看起来像鸭子，叫起来也像鸭子，那么你就是一只鸭子

func (x Xiaomi) Call() {
	fmt.Println("小米手机打电话")
}

func (x Xiaomi) SendMessage() {
	fmt.Println("小米手机发短信")
}

// OnePlus 手机
type OnePlus struct {
	PhoneName string
	Price     float32
}

func (o OnePlus) Call() {
	fmt.Println("一加手机打电话")
}

func (o OnePlus) SendMessage() {
	fmt.Println("一加手机发短信")
}

// 一个类型还可多实现，只要这个类型实现了接口的方法就是实现了接口
// 例如

type Player interface {
	Play()
}

type Worker interface {
	Work()
}

type Driver interface {
	Drive()
}

// 上面我定义了三个接口
// 符合go社区的短接口，玩家、上班族、司机

type Person struct {
	Name string
	Age  int
}

// 一个人可以同时上面几种身份，就拥有这些行为，下面实现接口

func (p Person) Play() {
	fmt.Println("到家了，我现在是游戏大师")
}

func (p Person) Work() {
	fmt.Println("上班了，我现在是公司牛马")
}

func (p Person) Drive() {
	fmt.Println("下班了，我在开车回家")
}

// 注意，同一个接口实现接受者类型必须一致，
// 不能一个是结构体，另一个是指针

// 接口还可以通过组合嵌套成一个大接口更全面的接口
type Flyer interface {
	Fly()
}

type Brid interface {
	Speak()
	// 其他方法
}

// 由于不是所有的鸟类都会飞，所以这里有一个飞行的接口
// 如果有鸟会飞就可以组合接口
// 这样同时实现Flyer和Brid也就是实现了FlyBrid接口，这个也体现了多实现
type FlyBrid interface {
	Brid
	Flyer
}

func main() {
	xiaomi := Xiaomi{}
	oneplus := OnePlus{}

	xiaomi.Call()
	xiaomi.SendMessage()

	fmt.Println("接口方式调用")

	var xface Phone = xiaomi
	xface.Call()
	xface.SendMessage()

	var oface Phone = oneplus
	oface.Call()
	oface.SendMessage()

	// 多实现示例
	fmt.Println("========= 多实现 ==========")

	p := Person{}

	// 玩家
	var player Player = p
	player.Play()

	// 牛马
	var worker Worker = p
	worker.Work()

	// 司机
	var driver Driver = p
	driver.Drive()

}
