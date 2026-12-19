package data

import (
	"sort"
)

type Interface interface {
	sort.Interface
}

func IsSorted(data Interface) bool {
	return sort.IsSorted(data)
}

func BubbleSort(data Interface) {
	for i := 0; i < data.Len(); i++ {
		for j := 0; j < data.Len()-i-1; j++ {
			if data.Less(j+1, j) {
				data.Swap(j, j+1)
			}
		}
	}
}

func SelectionSort(data Interface) {
	for i := 0; i < data.Len(); i++ {
		min := i
		for j := i + 1; j < data.Len(); j++ {
			if data.Less(j, min) {
				min = j
			}
		}
		data.Swap(min, i)
	}
}

// Sort sorts data.
func InsertionSort(data Interface) {
	insertionSort(data, 0, data.Len())
}

func insertionSort(data Interface, a, b int) {
	for i := a + 1; i < b; i++ {
		for j := i; j > a && data.Less(j, j-1); j-- {
			data.Swap(j, j-1)
		}
	}
}

var shellGap = []int{701, 301, 132, 57, 23, 10, 4, 1}

func ShellSort2(data Interface) {
	gaps := generateSedgweickGap(data.Len())
	for idx := len(gaps) - 1; idx >= 0; idx-- {
		gap := gaps[idx]
		for i := gap; i < data.Len(); i++ {
			j := i
			for j >= gap && data.Less(j, j-gap) {
				data.Swap(j, j-gap)
				j -= gap
			}
		}
	}
}

func generateSedgweickGap(max int) []int {
	var gaps []int
	k := 0
	for {
		var gap int
		if k == 0 {
			gap = 1
		} else {
			// gap = 1<<(2*k) + 3*(1<<(k-1)) + 1
			gap = (1 << uint(k)) + (1 << uint(k-1)) - 1
		}
		if gap > max {
			break
		}
		gaps = append(gaps, gap)
		k++
	}
	return gaps
}

func ShellSort(data Interface) {
	n := data.Len()
	gap := n&(n-1) - 1 // 2的幂次方减1
	for gap > 0 {
		for i := gap; i < n; i++ {
			j := i
			for j >= gap && data.Less(j, j-gap) {
				data.Swap(j, j-gap)
				j -= gap
			}
		}
		gap = (gap+1)>>1 - 1
	}
}

func HeapSort(data Interface) {
	// build heap
	for i := data.Len()/2 - 1; i >= 0; i-- {
		down(data, i, data.Len())
	}
	for i := data.Len() - 1; i > 0; i-- {
		data.Swap(0, i)  // swap root with last
		down(data, 0, i) // restore heap
	}
}

// 以大堆方式
func down(data Interface, i, n int) {
	parent := i
	for {
		maxChild := 2*parent + 1           // left child
		if maxChild >= n || maxChild < 0 { // j1 < 0 after int overflow
			break
		}
		if right := maxChild + 1; right < n && data.Less(maxChild, right) {
			maxChild = right
		}
		//  parent >= maxChild
		if !data.Less(parent, maxChild) {
			break
		}
		//  parent < maxChild
		data.Swap(parent, maxChild)
		parent = maxChild
	}
}

// 无法直到原始数据类型，只能使用手摇算法原地交换
func MergeSort(data Interface) {
	mSort(data, 0, data.Len()-1)
}

func mSort(data Interface, a, b int) {
	if a >= b {
		return
	}
	center := (a + b) / 2
	mSort(data, a, center)
	mSort(data, center+1, b)
	merge(data, a, center, b)
}

func merge(data Interface, a, center, b int) {
	// merge data[a:center] and data[center+1:b]
	left := a
	right := center + 1
	for left <= center && right <= b {
		if data.Less(left, right) {
			// 左侧元素小，已经在正确位置
			left++
		} else {
			// 右侧元素较小，需要把data[right]插入到data[left]
			// 找右块连续大于等于data[left]一起移动过去
			rEnd := right
			for rEnd+1 <= b && data.Less(rEnd+1, left) {
				rEnd++
			}
			// 交换 data[left...center]和data[right...rEnd]
			blockSwap(data, left, center, right, rEnd)
			movedCount := rEnd - right + 1
			left += movedCount
			center += movedCount
			right = rEnd + 1
		}
	}
}

// blockSwap交换两个相邻块[l1:r1]和[l2:r2]
func blockSwap(data Interface, l1, r1, l2, r2 int) {
	reverse(data, l1, r2)
	reverse(data, l1, l1+(r2-l2))
	reverse(data, l1+(r2-l2)+1, r2)
}

func reverse(data Interface, a, b int) {
	for a < b {
		data.Swap(a, b)
		a++
		b--
	}
}

func QuickSort(data Interface) {
	quicksort(data, 0, data.Len())
}

func quicksort(data Interface, a, b int) {
	var cutoff = 8
	if b-a <= cutoff {
		insertionSort(data, a, b)
		return
	}
	p := partition(data, a, b)
	// 递归排序[a,i)和(i+1,b]
	quicksort(data, a, p)
	quicksort(data, p+1, b)
}

// partition data[a:i,i+1:b-1]
func partition(data Interface, a, b int) int {
	pivot := median(data, a, (a+b)/2, b-1) // choose pivot
	data.Swap(pivot, b-1)                  // move pivot to end
	pivot = b - 1                          // pivot index
	i := a
	j := b - 2
	for {
		for i <= j && data.Less(i, pivot) {
			i++
		}
		for i <= j && data.Less(pivot, j) {
			j--
		}
		if i >= j {
			break
		}
		data.Swap(i, j)
		i++
		j--
	}
	// i 是第一个大于pivot的元素，j是最后一个小于等于pivot的元素
	// [0,1,2,...j,i,...,pivot]
	data.Swap(i, pivot)
	return i
}

// 三数取中法，返回b
func median(data Interface, a, b, c int) int {
	if data.Less(b, a) {
		data.Swap(a, b)
	}
	if data.Less(c, b) {
		data.Swap(b, c)
	}
	if data.Less(b, a) {
		data.Swap(a, b)
	}
	return b
}
