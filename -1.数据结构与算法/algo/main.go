package main

import (
	"fmt"
	"time"

	"github.com/keqing1314/algo/hash"
	"github.com/keqing1314/algo/nodelist"
	"github.com/keqing1314/algo/queue"
	"github.com/keqing1314/algo/stack"
)

func main() {
	reverseCall()
	reverse1Call()
	fmt.Println(plusOne([]int{9, 9, 9}))
	stackCall()
	queueCall()
	dqueueCall()
	fmt.Println("{}", match("{}"))
	fmt.Println("{([()])}", match("{([()])}"))
	fmt.Println("[][](){}", match("[][](){}"))
	fmt.Println("[]])9()", match("[]])9()"))
	fmt.Println("][{}()())]", match("][{}()())]"))
	fmt.Println("keqing", match("keqing"))
	safeMapCall()
}

// 链表返回调用
func reverseCall() {
	fmt.Println("==========链表反转普通实现==========")
	n1 := nodelist.New(1)
	n2 := nodelist.New(2)
	n3 := nodelist.New(3)
	n4 := nodelist.New(4)
	n5 := nodelist.New(5)

	n1.Next = n2
	n2.Next = n3
	n3.Next = n4
	n4.Next = n5

	fmt.Println("======反转前=======")
	curr := n1

	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}

	curr = nodelist.Reverse(n1)
	fmt.Println("======反转后=======")

	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}
}

// 链表返回调用
func reverse1Call() {
	fmt.Println("==========链表反转递归实现==========")
	n1 := nodelist.New(1)
	n2 := nodelist.New(2)
	n3 := nodelist.New(3)
	n4 := nodelist.New(4)
	n5 := nodelist.New(5)

	n1.Next = n2
	n2.Next = n3
	n3.Next = n4
	n4.Next = n5

	fmt.Println("======反转前=======")
	curr := n1

	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}

	curr = nodelist.Reverse1(n1)
	fmt.Println("======反转后=======")

	for curr != nil {
		fmt.Println(curr.Data)
		curr = curr.Next
	}
}

// 使用切片模拟竖式加法，加1
func plusOne(digits []int) []int {
	fmt.Println("==========plusOne==========")
	// 从最低位（数组末尾）开始模拟加 1
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++ // 不需要进位，直接加 1 后返回
			return digits
		}
		digits[i] = 0 // 当前位是 9，加 1 后变 0，继续向高位进位
	}

	// 能走到这里，说明原数组全部是 9，例如 [9, 9, 9]
	// 结果应为 [1, 0, 0, 0]
	return append([]int{1}, digits...)
}

func stackCall() {
	fmt.Println("==========stack==========")
	stack := stack.New[int](10)

	fmt.Println(stack.IsEmpty(), stack.Size())

	stack.Push(1)
	stack.Push(2)
	stack.Push(3)

	fmt.Println(stack.IsEmpty(), stack.Size())

	v, _ := stack.Pop()
	fmt.Println("弹出的值", v, "大小", stack.Size())

	v, _ = stack.Peek()
	fmt.Println("栈顶元素", v, "大小", stack.Size())

	fmt.Println(stack.IsEmpty(), stack.Size())
}

func queueCall() {
	fmt.Println("=========切片实现队列==========")
	queue := queue.New[string](3)

	queue.Push("刻晴")
	queue.Push("兹白")
	queue.Push("秧秧")

	v, _ := queue.Pop()
	fmt.Println("弹出元素", v)

	v, _ = queue.Peek()
	fmt.Println("队首元素", v)
}

func dqueueCall() {
	fmt.Println("=========切片实现双向队列==========")
	dqueue := queue.NewDqueue[string](3)

	dqueue.PushFront("刻晴")
	dqueue.PushBack("甘雨")
	dqueue.PushBack("兹白")

	v, _ := dqueue.PopBack()

	fmt.Println("出队尾元素", v)

	v, _ = dqueue.PeekBack()

	fmt.Println("队尾元素", v)

	v, _ = dqueue.PopFront()

	fmt.Println("出队首元素", v)

	v, _ = dqueue.PeekFront()

	fmt.Println("队首元素", v)
}

// 给定一个只包含 ()、[]、{} 这三类括号的字符串 s，请使用栈判断它是否合法。
// 合法序列须同时满足：每个右括号都必须与最近一个尚未配对的左括号类型匹配，
// 并且遍历结束后没有未配对的左括号。返回布尔值表示判断结果。
func match(str string) bool {
	if len(str)%2 != 0 {
		return false
	}
	stack := stack.New[rune](16)

	for _, v := range str {
		switch v {
		case '(':
			stack.Push(')')
		case '[':
			stack.Push(']')
		case '{':
			stack.Push('}')
		default:
			if stack.Size() == 0 {
				return false
			}
			s, ok := stack.Pop()
			if ok && s == v {
				return true
			}
		}
	}

	return false
}

// 安全获取
func safeMapCall() {
	agemp := hash.NewSafeMap[string, int]()

	go agemp.Store("刻晴", 24)
	go agemp.Store("兹白", 8623)
	go agemp.Store("绯雪", 32)

	time.Sleep(time.Millisecond * 100)

	fmt.Println("size", agemp.Size())

	v, ok := agemp.Load("绯雪")
	fmt.Println("绯雪", v, ok)

	v, ok = agemp.Load("甘雨")
	fmt.Println("甘雨", v, ok)

	agemp.Range(func(key string, val int) {
		fmt.Printf("key=%s,val=%d\n", key, val)
	})

}
