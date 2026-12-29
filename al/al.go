package al

import (
	"cmp"
	"sort"
)

// 二分查找,对已排序的数组进行查找，返回下标
func BinarySearch[E ~[]T, T cmp.Ordered](arr E, target T) int {
	left := 0
	right := len(arr)
	for left < right {
		mid := int(uint(left+right) >> 1)
		if arr[mid] == target {
			return mid
		}
		if arr[mid] < target {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return -1
}

// 最大子序列和,动态规划
func MaxSubSequenceSum[E ~[]T, T cmp.Ordered](arr E) T {
	if len(arr) == 0 {
		var zero T
		return zero
	}
	maxSum := arr[0]
	curSum := arr[0]
	var zero T
	for i := 1; i < len(arr); i++ {
		curSum += arr[i]
		if curSum > maxSum {
			maxSum = curSum
		}
		if cmp.Compare(curSum, zero) < 0 {
			curSum = zero
		}
	}
	return maxSum
}

// 查找集合中第k小的数
// 快速选择,k从0开始,最大值len(data)-1
func QuickSelect[E ~[]T, T cmp.Ordered](arr E, k int) T {
	if len(arr) == 0 {
		panic("empty array")
	}
	if k < 0 || k >= len(arr) {
		panic("invalid k")
	}
	return quickSelect(arr, 0, len(arr)-1, k)
}

func quickSelect[E ~[]T, T cmp.Ordered](arr E, left, right, k int) T {
	const cutoff = 0
	if right-left <= cutoff {
		insertionSort(arr, left, right)
		return arr[k]
	}
	p := partition(arr, left, right)
	if p < k {
		return quickSelect(arr, p+1, right, k)
	}
	if p > k {
		return quickSelect(arr, left, p-1, k)
	}
	// p==k
	return arr[k]
}

func partition[E ~[]T, T cmp.Ordered](arr E, left, right int) int {
	pivot := median3(arr, left, (left+right)/2, right)
	swap(arr, pivot, right)
	pivot = right
	i := left
	j := right - 1
	for {
		for i <= j && less(arr, i, pivot) {
			i++
		}
		for i <= j && less(arr, pivot, j) {
			j--
		}
		if i >= j {
			break
		}
		swap(arr, i, j)
		i++
		j--
	}
	swap(arr, i, pivot)
	return i
}

func median3[E ~[]T, T cmp.Ordered](data E, a, b, c int) int {
	if less(data, b, a) {
		swap(data, a, b)
	}
	if less(data, c, b) {
		swap(data, b, c)
	}
	if less(data, b, a) {
		swap(data, a, b)
	}
	return b
}

func insertionSort[E ~[]T, T cmp.Ordered](data E, a, b int) {
	for i := a + 1; i <= b; i++ {
		for j := i; j > a && less(data, j, j-1); j-- {
			swap(data, j, j-1)
		}
	}
}
func swap[E ~[]T, T cmp.Ordered](arr E, i, j int) {
	arr[i], arr[j] = arr[j], arr[i]
}

func less[E ~[]T, T cmp.Ordered](arr E, i, j int) bool {
	return arr[i] < arr[j]
}

// 进行部分排序，返回 k 或者 -1.
func QuickSelectT(arr sort.Interface, k int) int {
	if arr.Len() == 0 {
		return -1
	}
	if k < 0 || k >= arr.Len() {
		return -1
	}
	return quickSelectT(arr, 0, arr.Len()-1, k)
}

func quickSelectT(arr sort.Interface, left, right, k int) int {
	const cutoff = 0
	if right-left <= cutoff {
		insertionSortT(arr, left, right)
		return k
	}
	p := partitionT(arr, left, right)
	if p < k {
		return quickSelectT(arr, p+1, right, k)
	}
	if p > k {
		return quickSelectT(arr, left, p-1, k)
	}
	// p==k
	return k
}

func partitionT(arr sort.Interface, left, right int) int {
	pivot := median3T(arr, left, (left+right)/2, right)
	arr.Swap(pivot, right)
	pivot = right
	i := left
	j := right - 1
	for {
		for i <= j && arr.Less(i, pivot) {
			i++
		}
		for i <= j && arr.Less(pivot, j) {
			j--
		}
		if i >= j {
			break
		}
		arr.Swap(i, j)
		i++
		j--
	}
	arr.Swap(i, pivot)
	return i
}

func median3T(arr sort.Interface, a, b, c int) int {
	if arr.Less(b, a) {
		arr.Swap(a, b)
	}
	if arr.Less(c, b) {
		arr.Swap(b, c)
	}
	if arr.Less(b, a) {
		arr.Swap(a, b)
	}
	return b
}

func insertionSortT(arr sort.Interface, a, b int) {
	for i := a + 1; i <= b; i++ {
		for j := i; j > a && arr.Less(j, j-1); j-- {
			arr.Swap(j, j-1)
		}
	}
}

// 字符串kmp算法
func KMP(s, p string) int {
	next := getNext(p)
	i, j := 0, 0
	for i < len(s) && j < len(p) {
		if j == -1 || s[i] == p[j] {
			i++
			j++
		} else {
			j = next[j]
		}
	}
	if j == len(p) {
		return i - j
	}
	return -1
}

func getNext(p string) []int {
	next := make([]int, len(p))
	next[0] = -1
	i, j := 0, -1
	for i < len(p)-1 {
		if j == -1 || p[i] == p[j] {
			i++
			j++
			next[i] = j
		} else {
			j = next[j]
		}
	}
	return next
}
