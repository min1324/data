package queue

import (
	"container/list"
	"math/bits"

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

// ==================================== 以下队列使用无锁实现，并发不安全 ====================================
//
// ============================== 有容量限制环形数组队列，并发不安全 ================================
type RingQueue struct {
	head uint64
	tail uint64
	cap  uint64
	mask uint64 // mask=2^n-1>=cap
	arr  []any
}

func NewRingQueue(cap int) *RingQueue {
	var q RingQueue
	q.Init(cap)
	return &q
}

// Init implements [Interface].
func (r *RingQueue) Init(cap int) {
	r.cap = uint64(cap)
	r.mask = uint64(1<<bits.Len(uint(cap))) - 1
	r.arr = make([]any, r.mask+1)
}

// Len implements [Interface].
func (r *RingQueue) Len() int {
	return int(r.tail - r.head)
}

// Cap implements [Interface].
func (r *RingQueue) Cap() int {
	return int(r.cap)
}

// Empty implements [Interface].
func (r *RingQueue) Empty() bool {
	return r.head == r.tail
}

// Full implements [Interface].
func (r *RingQueue) Full() bool {
	return r.tail-r.head == r.cap
}

// Pop implements [Interface].
func (r *RingQueue) Pop() (val any, ok bool) {
	if r.Empty() {
		return nil, false
	}
	val = r.arr[r.head&r.mask]
	r.head++
	return val, true
}

// Push implements [Interface].
func (r *RingQueue) Push(val any) bool {
	if r.Full() {
		return false
	}
	r.arr[r.tail&r.mask] = val
	r.tail++
	return true
}

// Head implements [Interface].
func (r *RingQueue) Head() (val any, ok bool) {
	if r.Empty() {
		return nil, false
	}
	return r.arr[r.head&r.mask], true
}

// Tail implements [Interface].
func (r *RingQueue) Tail() (val any, ok bool) {
	if r.Empty() {
		return nil, false
	}
	return r.arr[(r.tail-1)&r.mask], true // tail已经指向下一个位置了，这里要减一
}

// All implements [Interface].
func (r *RingQueue) All() []any {
	res := make([]any, r.Len())
	for i := r.head; i < r.tail; i++ {
		res[i-r.head] = r.arr[i&r.mask]
	}
	return res
}

// Clean implements [Interface].
func (r *RingQueue) Clean() {
	r.head = r.tail
}

// ================================ 无容量限制数组队列，并发不安全 ================================

func NewSliceQueue(cap int) *SliceQueue {
	var q SliceQueue
	q.arr = make([]any, 0, cap)
	return &q
}

// 无容量限制数组队列
type SliceQueue struct {
	arr []any
}

// Init implements [Interface].
func (s *SliceQueue) Init(cap int) {
	s.arr = make([]any, 0, cap)
}

// Len implements [Interface].
func (s *SliceQueue) Len() int {
	return len(s.arr)
}

// Cap implements [Interface].
func (s *SliceQueue) Cap() int {
	return cap(s.arr)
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
	return false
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
	s.arr = append(s.arr, val)
	return true
}

// Head implements [Interface].
func (s *SliceQueue) Head() (val any, ok bool) {
	if s.Empty() {
		return nil, false
	}
	return s.arr[0], true
}

// Tail implements [Interface].
func (s *SliceQueue) Tail() (val any, ok bool) {
	if s.Empty() {
		return nil, false
	}
	return s.arr[len(s.arr)-1], true
}

// All implements [Interface].
func (s *SliceQueue) All() []any {
	var result = make([]any, s.Len())
	copy(result, s.arr)
	return result
}
