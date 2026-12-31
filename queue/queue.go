package queue

import (
	"math/bits"

	"github.com/min1324/data"
)

// 数据结构基础接口
type Base interface {
	// Cap() int
	// Len() int
	// Empty() bool
	// Full() bool
	// Push(val any) bool
	// Pop() (val any, ok bool)
	data.Base
}

type Interface interface {
	Base
	Init(cap int)
	Head() (val any, ok bool)
	Tail() (val any, ok bool)
}

func New(cap int) Interface {
	var q UnboundType[any]
	q.Init(cap)
	return &q
}

// ==================================== 以下队列并发不安全 ====================================

type Type[T any] struct {
	head uint64
	tail uint64
	cap  uint64
	mask uint64 // mask=2^n-1>=cap
	arr  []T
}

func NewType[T any](cap int) *Type[T] {
	var q Type[T]
	q.Init(cap)
	return &q
}

// Init implements [Interface].
func (r *Type[T]) Init(cap int) {
	r.cap = uint64(cap)
	r.mask = uint64(1<<bits.Len(uint(cap))) - 1
	r.arr = make([]T, r.mask+1)
}

// Len implements [Interface].
func (r *Type[T]) Len() int {
	return int(r.tail - r.head)
}

// Cap implements [Interface].
func (r *Type[T]) Cap() int {
	return int(r.cap)
}

// Empty implements [Interface].
func (r *Type[T]) Empty() bool {
	return r.head == r.tail
}

// Full implements [Interface].
func (r *Type[T]) Full() bool {
	return r.tail-r.head == r.cap
}

// Pop implements [Interface].
func (r *Type[T]) Pop() (val T, ok bool) {
	if r.Empty() {
		return val, false
	}
	val = r.arr[r.head&r.mask]
	r.head++
	return val, true
}

// Push implements [Interface].
func (r *Type[T]) Push(val T) bool {
	if r.Full() {
		return false
	}
	r.arr[r.tail&r.mask] = val
	r.tail++
	return true
}

// Head implements [Interface].
func (r *Type[T]) Head() (val T, ok bool) {
	if r.Empty() {
		return val, false
	}
	return r.arr[r.head&r.mask], true
}

// Tail implements [Interface].
func (r *Type[T]) Tail() (val T, ok bool) {
	if r.Empty() {
		return val, false
	}
	return r.arr[(r.tail-1)&r.mask], true // tail已经指向下一个位置了，这里要减一
}

// All implements [Interface].
func (r *Type[T]) All() []T {
	res := make([]T, r.Len())
	for i := r.head; i < r.tail; i++ {
		res[i-r.head] = r.arr[i&r.mask]
	}
	return res
}

// Clean implements [Interface].
func (r *Type[T]) Clean() {
	r.head = r.tail
}

// ================================ 无容量限制数组队列，并发不安全 ================================

func NewUnboundType[T any]() *UnboundType[T] {
	return &UnboundType[T]{}
}

// 无容量限制数组队列
type UnboundType[T any] struct {
	arr []T
}

// Init implements [Interface].
func (s *UnboundType[T]) Init(cap int) {
	s.arr = make([]T, 0, cap)
}

// Cap implements [Interface].
func (s *UnboundType[T]) Cap() int {
	return cap(s.arr)
}

// Len implements [Interface].
func (s *UnboundType[T]) Len() int {
	return len(s.arr)
}

// Empty implements [Interface].
func (s *UnboundType[T]) Empty() bool {
	return len(s.arr) == 0
}

// Full implements [Interface].
func (s *UnboundType[T]) Full() bool {
	return false
}

// Pop implements [Interface].
func (s *UnboundType[T]) Pop() (val T, ok bool) {
	if s.Empty() {
		return val, false
	}
	val = s.arr[0]
	s.arr = s.arr[1:]
	return val, true
}

// Push implements [Interface].
func (s *UnboundType[T]) Push(val T) bool {
	s.arr = append(s.arr, val)
	return true
}

// Head implements [Interface].
func (s *UnboundType[T]) Head() (val T, ok bool) {
	if s.Empty() {
		return val, false
	}
	return s.arr[0], true
}

// Tail implements [Interface].
func (s *UnboundType[T]) Tail() (val T, ok bool) {
	if s.Empty() {
		return val, false
	}
	return s.arr[len(s.arr)-1], true
}

// All implements [Interface].
func (s *UnboundType[T]) All() []T {
	var result = make([]T, s.Len())
	copy(result, s.arr)
	return result
}

// Clean implements [Interface].
func (s *UnboundType[T]) Clean() {
	s.arr = s.arr[:0]
}

// // ================================== Array，并发不安全 ==================================
// type Array []any

// // Init implements [Interface].
// func (a *Array) Init(cap int) {
// 	*a = make([]any, 0, cap)
// }

// // Cap implements [Interface].
// func (a *Array) Cap() int {
// 	return cap(*a)
// }

// // Len implements [Interface].
// func (a *Array) Len() int {
// 	return len(*a)
// }

// // Empty implements [Interface].
// func (a *Array) Empty() bool {
// 	return len(*a) == 0
// }

// // Full implements [Interface].
// func (a *Array) Full() bool {
// 	return false
// }

// // Pop implements [Interface].
// func (a *Array) Pop() (val any, ok bool) {
// 	if a.Empty() {
// 		return nil, false
// 	}
// 	val = (*a)[0]
// 	*a = (*a)[1:]
// 	return val, true
// }

// // Push implements [Interface].
// func (a *Array) Push(val any) bool {
// 	*a = append(*a, val)
// 	return true
// }

// // Head implements [Interface].
// func (a *Array) Head() (val any, ok bool) {
// 	if a.Empty() {
// 		return nil, false
// 	}
// 	return (*a)[0], true
// }

// // Tail implements [Interface].
// func (a *Array) Tail() (val any, ok bool) {
// 	if a.Empty() {
// 		return nil, false
// 	}
// 	return (*a)[len(*a)-1], true
// }

// // All implements [Interface].
// func (a *Array) All() []any {
// 	result := make([]any, a.Len())
// 	copy(result, *a)
// 	return result
// }

// // Clean implements [Interface].
// func (a *Array) Clean() {
// 	*a = (*a)[:0]
// }
