package heap_test

import (
	"testing"

	"github.com/min1324/data/heap"
)

type Interface interface {
	heap.Interface
	All() []any
	Clean()
}

func perHeap(t *testing.T, f func(t *testing.T, q Interface)) {
	testCase := []struct {
		name string
		q    Interface
	}{
		{
			name: "Unbound",
			q:    &heap.UnboundType[any]{},
		},
		{
			name: "Type",
			q:    &heap.Type[any]{},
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
	perHeap(t, func(t *testing.T, q Interface) {
		// 测试未初始化的堆
		if q.Len() != 0 || q.Cap() != 0 || !q.Empty() || len(q.All()) != 0 {
			t.Errorf("empty stack got len:%v,cap:%v,empty:%v,all:%v", q.Len(), q.Cap(), q.Empty(), len(q.All()))
		}
		head, ok := q.Top()
		if ok || head != nil {
			t.Errorf("empty Head Expected %v, got %v", nil, head)
		}
		v, ok := q.Pop()
		if ok || v != nil {
			t.Errorf("empty Pop Expected %v, got %v", nil, head)
		}
		q.Clean()
		if q.Len() != 0 {
			t.Errorf("empty Clean Expected %d, got %d", 0, q.Len())
		}

		// 测试初始化的堆
		var testArray = []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
		wantArray := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
		q.Init(len(testArray), func(a, b any) bool {
			v, _ := a.(int)
			w, _ := b.(int)
			return v < w
		})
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
		head, ok = q.Top()
		if ok && head != wantArray[0] {
			t.Errorf("Top Expected %d, got %v,%v", wantArray[0], head, ok)
		}

		// 测试Pop
		for _, v := range wantArray {
			got, ok := q.Pop()
			if !ok {
				t.Errorf("Pop Expected %d, got %v,!ok", v, got)
			}
			if got != v {
				t.Errorf("Pop Expected %d, got %v", v, got)
			}
		}

		for _, v := range testArray {
			q.Push(v)
		}
		// 测试All
		slice := q.All()
		if len(slice) != len(wantArray) {
			t.Errorf("All Expected %d, got %d", len(wantArray), len(slice))
		}
		for i, v := range wantArray {
			if slice[i] != v {
				t.Errorf("All Expected %d, got %d", v, slice[i])
			}
		}

		// 测试clean
		q.Clean()
		if q.Len() != 0 {
			t.Errorf("Clean Expected %d, got %d", 0, q.Len())
		}
		if q.Cap() != len(testArray) {
			t.Errorf("Clean Expected %d, got %d", len(testArray), q.Cap())
		}
		if len(q.All()) != 0 {
			t.Errorf("Clean Expected %d, got %d", 0, len(q.All()))
		}
		if v, ok := q.Pop(); ok || v != nil {
			t.Errorf("Clean Pop Expected %v, got %v", nil, v)
		}
		if v, ok := q.Top(); ok || v != nil {
			t.Errorf("Clean Head Expected %v, got %v", nil, v)
		}
	})
}

func TestType_Clone(t *testing.T) {
	testData := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	wantData := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var h heap.Type[int]
	h.Init(len(testData), func(a, b int) bool {
		return a < b
	})
	// 添加
	for _, v := range testData {
		h.Push(v)
	}
	// 检测添加
	if h.Len() != len(testData) {
		t.Errorf("Push Expected %d, got %d,len:%v,cap:%v", len(testData), h.Len(), h.Len(), h.Cap())
	}
	// 克隆
	cp := h.Clone()
	// 检测克隆长度，容量
	if cp.Len() != len(testData) {
		t.Errorf("Clone Expected len %d, got %d,len:%v,cap:%v", len(testData), cp.Len(), cp.Len(), cp.Cap())
	}
	if cp.Cap() != h.Cap() {
		t.Errorf("Clone Expected Cap %d, got %d,len:%v,cap:%v", h.Cap(), cp.Cap(), cp.Len(), cp.Cap())
	}
	// 检测克隆数据
	t.Logf("after clone len:%v,cap:%v", cp.Len(), cp.Cap())
	result := make([]int, 0, cp.Len())
	for {
		v, ok := cp.Pop()
		if !ok {
			break
		}
		result = append(result, v)
	}
	if len(result) != len(wantData) {
		t.Errorf("Clone Pop len Expected %d, got %d,len:%v,cap:%v", len(wantData), len(result), cp.Len(), cp.Cap())
	}
	for i := 0; i < len(wantData); i++ {
		if result[i] != wantData[i] {
			t.Errorf("Clone Pop Expected %d, got %d", wantData[i], result[i])
		}
	}
}

func TestType_All(t *testing.T) {
	testData := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	wantData := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var h heap.Type[int]
	h.Init(len(testData), func(a, b int) bool {
		return a < b
	})
	for _, v := range testData {
		h.Push(v)
	}
	if h.Len() != len(testData) {
		t.Errorf("Push Expected %d, got %d,len:%v,cap:%v", len(testData), h.Len(), h.Len(), h.Cap())
	}
	got := h.All()
	if len(got) != len(wantData) {
		t.Errorf("All len Expected %d, got %d", len(wantData), len(got))
	}
	for i := 0; i < len(wantData); i++ {
		if got[i] != wantData[i] {
			t.Errorf("All Expected %d, got %d", wantData[i], got[i])
		}
	}
}

func TestType_Full(t *testing.T) {
	var h heap.Type[int]
	h.Init(10, func(a, b int) bool {
		return a < b
	})
	if h.Full() {
		t.Errorf("Full Expected %v, got %v", false, h.Full())
	}
	for i := 0; i < h.Cap()<<1; i++ {
		h.Push(i)
	}
	if !h.Full() {
		t.Errorf("Full Expected %v, got %v", true, h.Full())
	}
}
