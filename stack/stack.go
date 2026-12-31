package stack

import "github.com/min1324/data"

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
	Top() (val any, ok bool)
}

func New(cap int) Interface {
	var s Type[any]
	s.Init(cap)
	return &s
}

// ==================================== 以下栈并发不安全 ====================================
func NewType[T any](cap int) *Type[T] {
	var s Type[T]
	s.Init(cap)
	return &s
}

type Type[T any] struct {
	cap int
	top int
	arr []T
}

// Init implements [Base].
func (u *Type[T]) Init(cap int) {
	u.arr = make([]T, cap)
	u.cap = cap
}

// Cap implements [Base].
func (u *Type[T]) Cap() int {
	return u.cap
}

// Len implements [Base].
func (u *Type[T]) Len() int {
	return u.top
}

// Empty implements [Base].
func (u *Type[T]) Empty() bool {
	return u.top == 0
}

// Full implements [Base].
func (u *Type[T]) Full() bool {
	return u.top == u.cap
}

// Pop implements [Base].
func (u *Type[T]) Pop() (val T, ok bool) {
	if u.Empty() {
		return val, false
	}
	u.top--
	return u.arr[u.top], true
}

// Push implements [Base].
func (u *Type[T]) Push(val T) bool {
	if u.Full() {
		return false
	}
	u.arr[u.top] = val
	u.top++
	return true
}

// Top implements [Base].
func (u *Type[T]) Top() (val T, ok bool) {
	if u.Empty() {
		return val, false
	}
	return u.arr[u.top-1], true
}

// All implements [Base].
func (u *Type[T]) All() []T {
	var result = make([]T, u.top)
	copy(result, u.arr[:u.top])
	// slices.Reverse(result)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// Clean implements [Base].
func (u *Type[T]) Clean() {
	u.top = 0
}

// ==================================== Unbound 的泛式实现，并发安全 =====================================

func NewUnboundType[T any]() *UnboundType[T] {
	return &UnboundType[T]{}
}

type UnboundType[T any] struct {
	arr []T
}

// Init implements [Base].
func (u *UnboundType[T]) Init(cap int) {
	u.arr = make([]T, 0, cap)
}

// Cap implements [Base].
func (u *UnboundType[T]) Cap() int {
	return cap(u.arr)
}

// Len implements [Base].
func (u *UnboundType[T]) Len() int {
	return len(u.arr)
}

// Empty implements [Base].
func (u *UnboundType[T]) Empty() bool {
	return len(u.arr) == 0
}

// Full implements [Base].
func (u *UnboundType[T]) Full() bool {
	return false
}

// Pop implements [Base].
func (u *UnboundType[T]) Pop() (val T, ok bool) {
	if u.Empty() {
		return val, false
	}
	top := len(u.arr) - 1
	val = u.arr[top]
	u.arr = u.arr[:top]
	return val, true
}

// Push implements [Base].
func (u *UnboundType[T]) Push(val T) bool {
	u.arr = append(u.arr, val)
	return true
}

// Top implements [Base].
func (u *UnboundType[T]) Top() (val T, ok bool) {
	if u.Empty() {
		return val, false
	}
	return u.arr[u.Len()-1], true
}

// All implements [Base].
func (u *UnboundType[T]) All() []T {
	var result = make([]T, u.Len())
	copy(result, u.arr)
	// 翻转数组
	// slices.Reverse(result)
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result
}

// Clean implements [Base].
func (u *UnboundType[T]) Clean() {
	u.arr = u.arr[:0]
}

// // =============================== Unbound ====================================

// func NewUnbound() Interface {
// 	return &Unbound{}
// }

// type Unbound struct {
// 	arr []any
// }

// // Init implements [Base].
// func (u *Unbound) Init(cap int) {
// 	u.arr = make([]any, 0, cap)
// }

// // Cap implements [Base].
// func (u *Unbound) Cap() int {
// 	return cap(u.arr)
// }

// // Len implements [Base].
// func (u *Unbound) Len() int {
// 	return len(u.arr)
// }

// // Empty implements [Base].
// func (u *Unbound) Empty() bool {
// 	return len(u.arr) == 0
// }

// // Full implements [Base].
// func (u *Unbound) Full() bool {
// 	return false
// }

// // Pop implements [Base].
// func (u *Unbound) Pop() (val any, ok bool) {
// 	if u.Empty() {
// 		return nil, false
// 	}
// 	top := len(u.arr) - 1
// 	val = u.arr[top]
// 	u.arr = u.arr[:top]
// 	return val, true
// }

// // Push implements [Base].
// func (u *Unbound) Push(val any) bool {
// 	u.arr = append(u.arr, val)
// 	return true
// }

// // Top implements [Base].
// func (u *Unbound) Top() (val any, ok bool) {
// 	if u.Empty() {
// 		return nil, false
// 	}
// 	return u.arr[u.Len()-1], true
// }

// // All implements [Base].
// func (u *Unbound) All() []any {
// 	var result = make([]any, u.Len())
// 	copy(result, u.arr)
// 	// 翻转数组
// 	// slices.Reverse(result)
// 	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
// 		result[i], result[j] = result[j], result[i]
// 	}
// 	return result
// }

// // Clean implements [Base].
// func (u *Unbound) Clean() {
// 	u.arr = u.arr[:0]
// }

// // ==================================== Array，并发安全 =====================================
// type Array []any

// func (u *Array) Init(cap int) {
// 	*u = make([]any, 0, cap)
// }

// // Cap implements [Interface].
// func (u *Array) Cap() int {
// 	return cap(*u)
// }

// // Len implements [Interface].
// func (u *Array) Len() int {
// 	return len(*u)
// }

// // Empty implements [Interface].
// func (u *Array) Empty() bool {
// 	return len(*u) == 0
// }

// // Full implements [Interface].
// func (u *Array) Full() bool {
// 	return false
// }

// // Pop implements [Interface].
// func (u *Array) Pop() (val any, ok bool) {
// 	if u.Empty() {
// 		return nil, false
// 	}
// 	top := len(*u) - 1
// 	val = (*u)[top]
// 	*u = (*u)[:top]
// 	return val, true
// }

// // Push implements [Interface].
// func (u *Array) Push(val any) bool {
// 	*u = append(*u, val)
// 	return true
// }

// // Top implements [Interface].
// func (u *Array) Top() (val any, ok bool) {
// 	if u.Empty() {
// 		return nil, false
// 	}
// 	return (*u)[u.Len()-1], true
// }

// // All implements [Interface].
// func (u *Array) All() []any {
// 	result := make([]any, len(*u))
// 	copy(result, *u)
// 	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
// 		result[i], result[j] = result[j], result[i]
// 	}
// 	return result
// }

// // Clean implements [Interface].
// func (u *Array) Clean() {
// 	*u = (*u)[:0]
// }
