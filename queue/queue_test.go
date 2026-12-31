package queue_test

import (
	"testing"

	"github.com/min1324/data/queue"
)

type Interface interface {
	queue.Interface
	All() []any
	Clean()
}

func perQueue(t *testing.T, f func(t *testing.T, q Interface)) {
	testCase := []struct {
		name string
		q    Interface
	}{
		{
			name: "Unbound",
			q:    &queue.UnboundType[any]{},
		},
		{
			name: "Type",
			q:    &queue.Type[any]{},
		},
		// {
		// 	name: "array",
		// 	q:    &queue.Array{},
		// },
	}
	for _, tt := range testCase {
		t.Run(tt.name, func(t *testing.T) {
			f(t, tt.q)
		})
	}
}

func TestInterface(t *testing.T) {
	perQueue(t, func(t *testing.T, q Interface) {
		// 测试未初始化的队列
		if q.Len() != 0 || q.Cap() != 0 || !q.Empty() || len(q.All()) != 0 {
			t.Errorf("empty queue got len:%v,cap:%v,empty:%v,all:%v", q.Len(), q.Cap(), q.Empty(), len(q.All()))
		}
		head, ok := q.Head()
		if ok || head != nil {
			t.Errorf("Head Expected %v, got %v", nil, head)
		}
		tail, ok := q.Tail()
		if ok || tail != nil {
			t.Errorf("tail Expected %v, got %v", nil, head)
		}
		v, ok := q.Pop()
		if ok || v != nil {
			t.Errorf("Pop Expected %v, got %v", nil, head)
		}
		q.Clean()
		if q.Len() != 0 {
			t.Errorf("Clean Expected %d, got %d", 0, q.Len())
		}

		// 测试初始化的队列
		var testArray = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		q.Init(len(testArray))
		if q.Len() != 0 {
			t.Errorf("Init Expected %d, got %d", 0, q.Len())
		}
		if q.Cap() != len(testArray) {
			t.Errorf("Init Expected %d, got %d", len(testArray), q.Cap())
		}
		if !q.Empty() {
			t.Errorf("Init Expected %v, got %v", true, q.Empty())
		}
		if q.Full() {
			t.Errorf("Init Expected %v, got %v", false, q.Full())
		}

		// 测试Push
		for _, v := range testArray {
			q.Push(v)
		}
		if q.Len() != len(testArray) {
			t.Errorf("Push Expected %d, got %d", len(testArray), q.Len())
		}

		// 测试Head和Tail
		head, ok = q.Head()
		if ok && head != testArray[0] {
			t.Errorf("Head Expected %d, got %d", testArray[0], head)
		}
		tail, ok = q.Tail()
		if ok && tail != testArray[len(testArray)-1] {
			t.Errorf("Tail Expected %d, got %v", testArray[len(testArray)-1], tail)
		}

		// 测试All
		slice := q.All()
		if len(slice) != len(testArray) {
			t.Errorf("All Expected %d, got %d", len(testArray), len(slice))
		}
		for i := 0; i < len(testArray); i++ {
			if slice[i] != testArray[i] {
				t.Errorf("len Expected %d, got %d", testArray[i], slice[i])
			}
		}

		// 测试Pop
		for i := 0; i < len(testArray); i++ {
			v, ok := q.Pop()
			if ok && v != testArray[i] {
				t.Errorf("Pop Expected %d, got %d", testArray[i], v)
			}
		}

		// 测试clean
		for _, v := range testArray {
			q.Push(v)
		}
		q.Clean()
		if q.Len() != 0 {
			t.Errorf("Clean Expected %d, got %d", 0, q.Len())
		}
		if len(q.All()) != 0 {
			t.Errorf("Clean Expected %d, got %d", 0, len(q.All()))
		}
		if v, ok := q.Pop(); ok || v != nil {
			t.Errorf("Clean Pop Expected %v, got %v", nil, v)
		}
		if v, ok := q.Head(); ok || v != nil {
			t.Errorf("Clean Head Expected %v, got %v", nil, v)
		}
		if v, ok := q.Tail(); ok || v != nil {
			t.Errorf("Clean Tail Expected %v, got %v", nil, v)
		}
	})
}

func TestSliceQueue_Clean(t *testing.T) {
	var q queue.UnboundType[any]
	q.Clean()
	if q.Len() != 0 {
		t.Errorf("Clean Expected %d, got %d", 0, q.Len())
	}
	if len(q.All()) != 0 {
		t.Errorf("Clean Expected %d, got %d", 0, len(q.All()))
	}
	if v, ok := q.Pop(); ok || v != nil {
		t.Errorf("Clean Pop Expected %v, got %v", nil, v)
	}
	if v, ok := q.Head(); ok || v != nil {
		t.Errorf("Clean Head Expected %v, got %v", nil, v)
	}
	if v, ok := q.Tail(); ok || v != nil {
		t.Errorf("Clean Tail Expected %v, got %v", nil, v)
	}
}
