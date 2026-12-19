package data

import "github.com/min1324/stack"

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
