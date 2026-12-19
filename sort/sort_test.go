package data_test

import (
	data "data/sort"
	"fmt"
	"math/rand"
	"sync/atomic"
	"testing"
)

type testFunc func(arr data.Interface)

type array []int

var (
	swapTimes atomic.Uint32
	cmpTimes  atomic.Uint32
)

func (a array) Len() int { return len(a) }
func (a array) Less(i, j int) bool {
	cmpTimes.Add(1)
	return a[i] < a[j]
}
func (a array) Swap(i, j int) {
	swapTimes.Add(1)
	a[i], a[j] = a[j], a[i]
}

func reset() {
	swapTimes.Store(0)
	cmpTimes.Store(0)
}

func show(name string) {
	fmt.Printf("%v sort cmp:%v,swap:%v\n", name, cmpTimes.Load(), swapTimes.Load())
	reset()
}

var (
	testValue []int
	cap       = 10000
)

func init() {
	testValue = make([]int, cap)
	for i := range testValue {
		testValue[i] = rand.Intn(cap)
	}
}

func TestArray(t *testing.T) {
	var arr array
	if arr.Len() != 0 {
		t.Errorf("Expected empty array, got %d elements", arr.Len())
	}
	arr = append(arr, 1, 2, 3)
	if arr.Len() != 3 || arr[0] != 1 || arr[1] != 2 || arr[2] != 3 {
		t.Errorf("Expected array with 3 elements, got %d elements", arr.Len())
	}

	arr = array{1, 2}
	if !arr.Less(0, 1) {
		t.Errorf("Expected 1 to be less than 2, but it is not")
	}

	arr = array{1, 2}
	arr.Swap(0, 1)
	if arr[0] != 2 || arr[1] != 1 {
		t.Errorf("Expected array to be swapped, but %d is not equal to %d", arr[0], arr[1])
	}
}

func testSort(t *testing.T, name string, sortFunc testFunc) {
	// // Test with an empty array
	// arr := array{}
	// sortFunc(array(arr))
	// if arr.Len() != 0 {
	// 	t.Errorf("Expected empty array, got %d elements", arr.Len())
	// }

	// // Test with an array of one element
	// arr = array{1}
	// sortFunc(array(arr))
	// if arr.Len() != 1 || arr[0] != 1 {
	// 	t.Errorf("Expected array with one element, got %d elements", arr.Len())
	// }

	reset()
	// Test with an array of multiple elements
	var arr array = make(array, cap)
	copy(arr, testValue)
	sortFunc(array(arr))
	if !data.IsSorted(arr) {
		t.Errorf("Expected array to be sorted,but not :%v", arr)
	}
	show(name)
}

// BubbleSort sort cmp:50004999,swap:24963064
// SelectionSort sort cmp:50004999,swap:10000
// InsertionSort sort cmp:24983050,swap:24963064
// ShellSort sort cmp:232300,swap:117950
// ShellSort2 sort cmp:252264,swap:129867
// HeapSort sort cmp:245223,swap:124144
// MergeSort sort cmp:160128,swap:15772966
// QuickSort sort cmp:156036,swap:38166
func TestSort(t *testing.T) {
	testFunc := []struct {
		name string
		f    testFunc
	}{
		{"BubbleSort", data.BubbleSort},
		{"SelectionSort", data.SelectionSort},
		{"InsertionSort", data.InsertionSort},
		{"ShellSort", data.ShellSort},
		{"ShellSort2", data.ShellSort2},
		{"HeapSort", data.HeapSort},
		{"MergeSort", data.MergeSort},
		{"QuickSort", data.QuickSort},
	}
	for _, f := range testFunc {
		testSort(t, f.name, f.f)
	}
	t.Fail()
}
