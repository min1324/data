package data

import (
	"github.com/min1324/heap"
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

func New(cap int, f func(a, b any) bool) Interface {
	var s Heap
	s.Init(cap, f)
	return &s
}

type Heap struct {
	heap.SliceHeap
}
