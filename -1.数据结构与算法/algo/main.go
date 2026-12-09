package main

import (
	"fmt"

	"github.com/keqing1314/algo/nodelist"
)

func main() {
	reverseCall()
}

// 链表返回调用
func reverseCall() {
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
