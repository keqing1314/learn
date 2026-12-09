// 队列结构, 先进先出
package queue

// 有限队列，Cap是容量会限制(切片实现方式)
type Queue[T any] struct {
	Data []T
	Cap  int
}

func New[T any](cap int) *Queue[T] {
	return &Queue[T]{
		Cap:  cap,
		Data: make([]T, 0, cap),
	}
}

// 提供Pop、Peek、Push 事件复杂度都是O(1)

// Push方法，向队列添加元素
func (q *Queue[T]) Push(item T) bool {
	if len(q.Data) >= q.Cap {
		return false
	}
	q.Data = append(q.Data, item)
	return true
}

// Pop方法，取出队首元素，并返回
func (q *Queue[T]) Pop() (T, bool) {
	var res T
	if len(q.Data) == 0 {
		return res, false
	}

	res = q.Data[0]
	q.Data = q.Data[1:]
	return res, true
}

// Peek方法，返回队首元素
func (q *Queue[T]) Peek() (T, bool) {
	var res T
	if len(q.Data) == 0 {
		return res, false
	}

	res = q.Data[0]
	return res, true
}
