package heap

import (
	"data"

	hp "github.com/min1324/heap"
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
	Init(cap int, f func(a, b any) bool)
	Top() (val any, ok bool)
}

func New(cap int, f func(a, b any) bool) Interface {
	return NewUnbound(cap, f)
}

// ==================================== 以下堆并发不安全 ====================================

func NewType[T any](cap int, f func(a, b T) bool) *Type[T] {
	var h Type[T]
	h.Init(cap, f)
	return &h
}

type Type[T any] struct {
	arr array[T]
}

// Init implements [Interface].
func (h *Type[T]) Init(cap int, f func(a, b T) bool) {
	h.arr.Init(cap, f)
}

// Cap implements [Interface].
func (h *Type[T]) Cap() int {
	return cap(h.arr.array)
}

// Len implements [Interface].
func (h *Type[T]) Len() int {
	return h.arr.Len()
}

// Empty implements [Interface].
func (h *Type[T]) Empty() bool {
	return h.Len() == 0
}

// Full implements [Interface].
func (h *Type[T]) Full() bool {
	return h.Len() == h.Cap()
}

// Pop implements [Interface].
func (h *Type[T]) Pop() (val T, ok bool) {
	if h.Empty() {
		return val, false
	}
	val = hp.Pop(&h.arr)
	return val, true
}

// Push implements [Interface].
func (h *Type[T]) Push(x T) bool {
	if h.Full() {
		return false
	}
	hp.Push(&h.arr, x)
	return true
}

// Top implements [Interface].
func (h *Type[T]) Top() (val T, ok bool) {
	if h.Empty() {
		return val, false
	}
	val = h.arr.array[0]
	return val, true
}

func (h *Type[T]) Clone() *Type[T] {
	var cp Type[T]
	cp.arr.less = h.arr.less
	cp.arr.array = make([]T, h.arr.Len())
	copy(cp.arr.array, h.arr.array)
	return &cp
}

// Slice implements [Interface].
func (h *Type[T]) All() []T {
	cp := h.Clone()
	vlen := cp.Len()
	var result = make([]T, 0, vlen)
	for i := 0; i < vlen; i++ {
		val := hp.Pop(&cp.arr)
		result = append(result, val)
	}
	return result
}

// Clean implements [Interface].
func (h *Type[T]) Clean() {
	h.arr.array = h.arr.array[:0]
}

// ==================================== array实现heap接口 ====================================

// 实现hp.Interface接口
type array[T any] struct {
	less  func(a, b T) bool
	array []T
}

func (s *array[T]) Init(cap int, f func(a, b T) bool) {
	s.array = make([]T, 0, cap)
	s.less = f
}

func (s *array[T]) Len() int {
	return len(s.array)
}

func (s *array[T]) Less(i int, j int) bool {
	return s.less(s.array[i], s.array[j])
}

func (s *array[T]) Swap(i int, j int) {
	s.array[i], s.array[j] = s.array[j], s.array[i]
}

func (s *array[T]) Pop() T {
	n := s.Len() - 1
	v := s.array[n]
	s.array = s.array[:n]
	return v
}

func (s *array[T]) Push(x T) {
	s.array = append(s.array, x)
}

// ================================ 无容量Unbound，并发不安全 ================================

func NewUnbound(cap int, f func(a, b any) bool) Interface {
	var h Unbound
	h.Init(cap, f)
	return &h
}

// 无容量限堆
type Unbound struct {
	arr array[any]
}

// Init implements [Interface].
func (u *Unbound) Init(cap int, f func(a any, b any) bool) {
	u.arr.Init(cap, f)
}

// Cap implements [Interface].
func (u *Unbound) Cap() int {
	return cap(u.arr.array)
}

// Len implements [Interface].
func (u *Unbound) Len() int {
	return u.arr.Len()
}

// Empty implements [Interface].
func (u *Unbound) Empty() bool {
	return u.Len() == 0
}

// Full implements [Interface].
func (u *Unbound) Full() bool {
	return false
}

// Pop implements [Interface].
func (u *Unbound) Pop() (val any, ok bool) {
	if u.Empty() {
		return val, false
	}
	val = hp.Pop(&u.arr)
	return val, true
}

// Push implements [Interface].
func (u *Unbound) Push(x any) bool {
	hp.Push(&u.arr, x)
	return true
}

// Top implements [Interface].
func (u *Unbound) Top() (val any, ok bool) {
	if u.Empty() {
		return val, false
	}
	val = u.arr.array[0]
	return val, true
}
func (h *Unbound) Clone() *Unbound {
	var cp Unbound
	cp.arr.less = h.arr.less
	cp.arr.array = make([]any, h.arr.Len())
	copy(cp.arr.array, h.arr.array)
	return &cp
}

// All implements [Interface].
func (u *Unbound) All() []any {
	cp := u.Clone()
	vlen := cp.Len()
	var result = make([]any, 0, vlen)
	for i := 0; i < vlen; i++ {
		val := hp.Pop(&cp.arr)
		result = append(result, val)
	}
	return result
}

// Clean implements [Interface].
func (u *Unbound) Clean() {
	u.arr.array = u.arr.array[:0]
}
