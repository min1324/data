package queue_test

import (
	"data/queue"
	"testing"
)

func TestQueue(t *testing.T) {
	testCase := []struct {
		name string
		q    queue.Interface
	}{
		{
			name: "SliceQueue",
			q:    &queue.SliceQueue{},
		},
		{
			name: "RingQueue",
			q:    &queue.RingQueue{},
		},
	}
	for _, tt := range testCase {

		t.Run(tt.name, func(t *testing.T) {
			testInterface(t, tt.q)
		})
	}
}

func testInterface(t *testing.T, q queue.Interface) {
	var testArray = []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	q.Init(len(testArray))
	t.Logf("queue Init len:%v,cap:%v,empty:%v,full:%v", q.Len(), q.Cap(), q.Empty(), q.Full())
	for _, v := range testArray {
		q.Push(v)
	}
	t.Logf("queue Push len:%v,cap:%v,empty:%v,full:%v", q.Len(), q.Cap(), q.Empty(), q.Full())
	head, ok := q.Head()
	if ok && head != testArray[0] {
		t.Errorf("Head Expected %d, got %d", testArray[0], head)
	}
	tail, ok := q.Tail()
	if ok && tail != testArray[len(testArray)-1] {
		t.Errorf("Tail Expected %d, got %v", testArray[len(testArray)-1], tail)
	}
	slice := q.All()
	if len(slice) != len(testArray) {
		t.Errorf("All Expected %d, got %d", len(testArray), len(slice))
	}
	for i := 0; i < len(testArray); i++ {
		if slice[i] != testArray[i] {
			t.Errorf("len Expected %d, got %d", testArray[i], slice[i])
		}
	}

	for i := 0; i < len(testArray); i++ {
		v, ok := q.Pop()
		if ok && v != testArray[i] {
			t.Errorf("Pop Expected %d, got %d", testArray[i], v)
		}
	}
}
