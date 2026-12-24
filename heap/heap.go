package heap

import (
	hp "github.com/min1324/heap"
)

type Interface interface {
	Init(cap int, f func(a, b any) bool)
	Cap() int
	Len() int
	Empty() bool
	Full() bool
	Push(x any) bool
	Pop() (val any, ok bool)
	Top() (val any, ok bool)
	Slice() []any
}

func NewHeap[T any](cap int, f func(a, b T) bool) *Heap[T] {
	var h Heap[T]
	h.Init(cap, f)
	return &h
}

type Heap[T any] struct {
	sh SliceHeap[T]
}

// Cap implements [Interface].
func (h *Heap[T]) Cap() int {
	return cap(h.sh.array)
}

// Empty implements [Interface].
func (h *Heap[T]) Empty() bool {
	return h.sh.Len() == 0
}

// Full implements [Interface].
func (h *Heap[T]) Full() bool {
	return h.sh.Len() == cap(h.sh.array)
}

// Init implements [Interface].
func (h *Heap[T]) Init(cap int, f func(a, b T) bool) {
	h.sh.array = make([]T, 0, cap)
	h.sh.less = f
}

// Len implements [Interface].
func (h *Heap[T]) Len() int {
	return h.sh.Len()
}

// Pop implements [Interface].
func (h *Heap[T]) Pop() (val T, ok bool) {
	if h.Empty() {
		return val, false
	}
	val = hp.Pop(&h.sh)
	return val, true
}

// Push implements [Interface].
func (h *Heap[T]) Push(x T) bool {
	hp.Push(&h.sh, x)
	return true
}

// Slice implements [Interface].
func (h *Heap[T]) Slice() []T {
	var arr = make([]T, h.Len())
	var result = make([]T, h.Len())
	copy(arr, h.sh.array)
	for i := 0; i < len(arr); i++ {
		val := hp.Pop(&h.sh)
		result[i] = val
	}
	copy(h.sh.array, arr)
	return result
}

// Top implements [Interface].
func (h *Heap[T]) Top() (val any, ok bool) {
	if h.Empty() {
		return val, false
	}
	val = h.sh.array[0]
	return val, true
}

type SliceHeap[T any] struct {
	less  func(a, b T) bool
	array []T
}

func (s *SliceHeap[T]) Len() int {
	return len(s.array)
}

func (s *SliceHeap[T]) Less(i int, j int) bool {
	return s.less(s.array[i], s.array[j])
}

func (s *SliceHeap[T]) Swap(i int, j int) {
	s.array[i], s.array[j] = s.array[j], s.array[i]
}

func (s *SliceHeap[T]) Pop() T {
	if s.Len() == 0 {
		return *new(T)
	}
	n := s.Len() - 1
	v := s.array[n]
	s.array = s.array[:n-1]
	return v
}

func (s *SliceHeap[T]) Push(x T) {
	s.array = append(s.array, x)
}
