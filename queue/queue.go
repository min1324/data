package data

import "github.com/min1324/queue"

type Interface interface {
	Init(cap int)
	Cap() int
	Len() int
	Empty() bool
	Full() bool
	Push(val any) bool
	Pop() (val any, ok bool)
	Head() (val any, ok bool)
	Tail() (val any, ok bool)
	Clean()
	All() []any
}

type Queue struct {
	queue.LockFree
}

func New(cap int) Interface {
	var q Queue
	q.Init(cap)
	return &q
}
