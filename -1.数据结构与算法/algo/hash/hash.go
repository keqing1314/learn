package hash

import "sync"

// 安全map-基于sync.Mutex
// 也可以基于sync.RWMutex实现，或者直接使用sync.Map
type SafeMap[K comparable, V any] struct {
	data map[K]V
	lock sync.RWMutex
}

// 创建安全map实例，默认长度16
func NewSafeMap[K comparable, V any]() *SafeMap[K, V] {
	return &SafeMap[K, V]{
		data: make(map[K]V, 16),
	}
}

// 提供Store Load Remove 三个方法

// Store方法，向map中添加数据
func (s *SafeMap[K, V]) Store(key K, val V) {
	s.lock.Lock()
	defer s.lock.Unlock()
	s.data[key] = val
}

// Load方法，从map中根据key获取数据
func (s *SafeMap[K, V]) Load(key K) (V, bool) {
	s.lock.RLock()
	defer s.lock.RUnlock()
	val, ok := s.data[key]
	return val, ok
}

// Remove方法，从map删除数据，根据key
func (s *SafeMap[K, V]) Remove(key K) {
	s.lock.Lock()
	defer s.lock.Unlock()
	delete(s.data, key)
}

// Size 获取map的长度
func (s *SafeMap[K, V]) Size() int {
	return len(s.data)
}

// Range 用于遍历这个map的方法
func (s *SafeMap[K, V]) Range(f func(key K, val V)) {
	for k, v := range s.data {
		f(k, v)
	}
}
