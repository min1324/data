package data

import (
	"slices"

	"github.com/min1324/stack"
)

type Interface interface {
	Init(cap int)
	Cap() int
	Len() int
	Empty() bool
	Full() bool
	Push(val any) bool
	Pop() (val any, ok bool)
	Top() (val any, ok bool)
	Clean()
	All() []any
}

type Stack struct {
	stack.MuxSlice
}

func New(cap int) Interface {
	var s Stack
	s.Init(cap)
	return &s
}

// ==================================== 以下栈使用无锁实现，并发不安全 ====================================
//

type UnsafeStack struct {
	cap uint64
	top uint64
	arr []any
}

// All implements [Interface].
func (u *UnsafeStack) All() []any {
	var result = make([]any, u.top)
	copy(result, u.arr[:u.top])
	slices.Reverse(result)
	return result
}

// Cap implements [Interface].
func (u *UnsafeStack) Cap() int {
	return int(u.cap)
}

// Clean implements [Interface].
func (u *UnsafeStack) Clean() {
	u.top = 0
}

// Empty implements [Interface].
func (u *UnsafeStack) Empty() bool {
	return u.top == 0
}

// Full implements [Interface].
func (u *UnsafeStack) Full() bool {
	return u.top == u.cap
}

// Init implements [Interface].
func (u *UnsafeStack) Init(cap int) {
	u.arr = make([]any, cap)
	u.cap = uint64(cap)
}

// Len implements [Interface].
func (u *UnsafeStack) Len() int {
	return int(u.top)
}

// Pop implements [Interface].
func (u *UnsafeStack) Pop() (val any, ok bool) {
	if u.top == 0 {
		return nil, false
	}
	u.top--
	return u.arr[u.top], true
}

// Push implements [Interface].
func (u *UnsafeStack) Push(val any) bool {
	if u.top == u.cap {
		return false
	}
	u.arr[u.top] = val
	u.top++
	return true
}

// Top implements [Interface].
func (u *UnsafeStack) Top() (val any, ok bool) {
	if u.top == 0 {
		return nil, false
	}
	return u.arr[u.top-1], true
}
