// 链表结构
package nodelist

type NodeList[T any] struct {
	Data T
	Next *NodeList[T]
}

// 创建链表
func New[T any](data T) *NodeList[T] {
	return &NodeList[T]{Data: data}
}

// 反转链表函数
func Reverse[T any](head *NodeList[T]) *NodeList[T] {
	var prev *NodeList[T]
	curr := head

	for curr != nil {
		next := curr.Next
		curr.Next = prev
		prev = curr
		curr = next
	}

	return prev
}

// 反转链表递归实现
func Reverse1[T any](head *NodeList[T]) *NodeList[T] {
	if head == nil || head.Next == nil {
		return head
	}

	newHead := Reverse1(head.Next)
	// 1 -> 2 -> 3 -> 4 -> 5

	// 链表反转
	head.Next.Next = head
	head.Next = nil

	return newHead
}
