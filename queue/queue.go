package data

import (
	"container/list"

	"github.com/min1324/queue"
)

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
	list.New()
	var q Queue
	q.Init(cap)
	return &q
}

type SliceQueue struct {
	cap int
	arr []any
}

// All implements [Interface].
func (s *SliceQueue) All() []any {
	var result = make([]any, s.cap)
	copy(result, s.arr)
	return result
}

// Cap implements [Interface].
func (s *SliceQueue) Cap() int {
	return s.cap
}

// Clean implements [Interface].
func (s *SliceQueue) Clean() {
	s.arr = s.arr[:0]
}

// Empty implements [Interface].
func (s *SliceQueue) Empty() bool {
	return len(s.arr) == 0
}

// Full implements [Interface].
func (s *SliceQueue) Full() bool {
	return len(s.arr) == s.cap
}

// Head implements [Interface].
func (s *SliceQueue) Head() (val any, ok bool) {
	if s.Empty() {
		return nil, false
	}
	return s.arr[0], len(s.arr) > 0
}

// Init implements [Interface].
func (s *SliceQueue) Init(cap int) {
	s.cap = cap
	s.arr = make([]any, 0, cap)
}

// Len implements [Interface].
func (s *SliceQueue) Len() int {
	return len(s.arr)
}

// Pop implements [Interface].
func (s *SliceQueue) Pop() (val any, ok bool) {
	if s.Empty() {
		return nil, false
	}
	val = s.arr[0]
	s.arr = s.arr[1:]
	return val, true
}

// Push implements [Interface].
func (s *SliceQueue) Push(val any) bool {
	if s.Full() {
		return false
	}
	s.arr = append(s.arr, val)
	return true
}

// Tail implements [Interface].
func (s *SliceQueue) Tail() (val any, ok bool) {
	if s.Empty() {
		return nil, false
	}
	return s.arr[len(s.arr)-1], len(s.arr) > 0
}

func NewSliceQueue(cap int) *SliceQueue {
	var q SliceQueue
	q.arr = make([]any, 0, cap)
	return &q
}
