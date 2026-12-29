package al_test

import (
	"testing"

	"github.com/min1324/data/al"
)

func TestMaxSubSequenceSum(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		arr  []int
		want int
	}{
		// TODO: Add test cases.
		{"正常情况", []int{1, -2, 3, 10, -4, 7, 2, -5}, 18},
		{"全负数", []int{-1, -2, -3, -4, -5}, -1},
		{"全正数", []int{1, 2, 3, 4, 5}, 15},
		{"空数组", []int{}, 0},
		{"单个元素", []int{1}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := al.MaxSubSequenceSum(tt.arr)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("MaxSubSequenceSum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuickSelect(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		arr  []int
		k    int
		want int
	}{
		// TODO: Add test cases.
		{"正常情况", []int{1, 2, 3, 4, 5}, 2, 3},
		{"单个元素", []int{1}, 0, 1},
		{"k等于0", []int{1, 2, 3, 4, 5}, 0, 1},
		{"数组中有负数", []int{-1, -2, -3, -4, -5}, 2, -3},
		{"数组中有重复元素", []int{1, 2, 2, 3, 4, 5}, 2, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := al.QuickSelect(tt.arr, tt.k)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("QuickSelect() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBinarySearch(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		arr    []int
		target int
		want   int
	}{
		// TODO: Add test cases.
		{"正常情况", []int{1, 2, 3, 4, 5}, 3, 2},
		{"左边界情况", []int{1, 2, 3, 4, 5}, 1, 0},
		{"右边界情况", []int{1, 2, 3, 4, 5}, 5, 4},
		{"数组中无此元素", []int{1, 2, 3, 4, 5}, 6, -1},
		{"数组中有重复元素", []int{1, 2, 2, 3, 4, 5}, 2, 1},
		{"数组中有负数", []int{-1, -2, -3, -4, -5}, -3, 2},
		{"空数组", []int{}, 1, -1},
		{"单个元素", []int{1}, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := al.BinarySearch(tt.arr, tt.target)
			// TODO: update the condition below to compare got with tt.want.
			if got != tt.want {
				t.Errorf("BinarySearch(%v) = %v, want %v", tt.target, got, tt.want)
			}
		})
	}
}
