// 栈结构
package stack

// stack结构体
// 一个底层切片，一个容量来限制长度
type Stack[T any] struct {
	Data []T
	Cap  int
}

// 初始化，初始化容量和底层存储数据的切片
func New[T any](cap int) *Stack[T] {
	return &Stack[T]{
		Cap:  cap,
		Data: make([]T, 0, cap),
	}
}

// 为Stack提供Pop、Push、Peek、Size、IsEmpty方法

// Push 方法，向栈中添加元素
func (s *Stack[T]) Push(item T) bool {
	// if size(s.Data) >= s.Cap {
	// 	return false
	// }
	s.Data = append(s.Data, item)
	return true
}

// size 函数，获取当前栈的数组大小
func size[T any](data []T) int {
	return len(data)
}

// Size方法，获取栈的大小
func (s *Stack[T]) Size() int {
	return size(s.Data)
}

// Pop方法， 弹出栈顶元素，并返回
func (s *Stack[T]) Pop() (T, bool) {
	var res T
	if size(s.Data) == 0 {
		return res, false
	}

	res = s.Data[size(s.Data)-1]
	s.Data = s.Data[:size(s.Data)-1]
	return res, true
}

// Peek方法，返回栈顶元素
func (s *Stack[T]) Peek() (T, bool) {
	var res T
	if size(s.Data) == 0 {
		return res, false
	}
	res = s.Data[size(s.Data)-1]
	return res, true
}

// IsEmpty方法，判断是否为空
func (s *Stack[T]) IsEmpty() bool {
	return size(s.Data) == 0
}
