// 队列结构, 先进先出
package queue

// 队列(切片实现方式)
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
	// if len(q.Data) >= q.Cap {
	// 	return false
	// }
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

// ======= 双向队列 =========
type Dqueue[T any] struct {
	Data []T
	Cap  int
}

// 创建双向队列示例
func NewDqueue[T any](cap int) *Dqueue[T] {
	return &Dqueue[T]{
		Cap:  cap,
		Data: make([]T, 0, cap),
	}
}

// 提供以下方法
// PushFront PopFront PeekFront
// PushBack PopBack PeekBack

// PushFront方法 从队首添加元素
func (d *Dqueue[T]) PushFront(item T) {
	d.Data = append([]T{item}, d.Data...)
}

// PopFront方法 弹出队首元素，并返回
func (d *Dqueue[T]) PopFront() (T, bool) {
	var res T
	if len(d.Data) == 0 {
		return res, false
	}
	res = d.Data[0]
	d.Data = d.Data[1:]
	return res, true
}

// PeekFront方法 从队首返回第一个元素
func (d *Dqueue[T]) PeekFront() (T, bool) {
	var res T
	if len(d.Data) == 0 {
		return res, false
	}
	res = d.Data[0]
	return res, true
}

// PushBack方法，从队尾添加元素
func (d *Dqueue[T]) PushBack(item T) {
	d.Data = append(d.Data, item)
}

// PopBack方法，从队尾弹出元素，并返回
func (d *Dqueue[T]) PopBack() (T, bool) {
	var res T
	if len(d.Data) == 0 {
		return res, false
	}
	res = d.Data[len(d.Data)-1]
	d.Data = d.Data[:len(d.Data)-1]
	return res, true
}

// PeekBack方法，从队尾返回元素
func (d *Dqueue[T]) PeekBack() (T, bool) {
	var res T
	if len(d.Data) == 0 {
		return res, false
	}
	res = d.Data[len(d.Data)-1]
	return res, true
}
