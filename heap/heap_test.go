package heap_test

import (
	"testing"

	"data/heap"
)

func TestHeap(t *testing.T) {
	// TODO
	var h heap.Heap[int]
	data := []int{10, 9, 8, 7, 6, 5, 4, 3, 2, 1}
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	for _, v := range data {
		h.Push(v)
	}
	for i := 0; i < len(want); i++ {
		val, ok := h.Pop()
		if ok && val != want[i] {
			t.Errorf("want %v, got %v", want[i], val)
		}
	}
}
