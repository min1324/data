package data

import (
	"math/bits"
	"sort"
)

type Interface interface {
	sort.Interface
}

func IsSorted(data Interface) bool {
	return sort.IsSorted(data)
}

/*
1. 什么是冒泡排序？
冒泡排序是一种简单的排序算法，它重复地遍历要排序的数列，一次比较两个元素，如果它们的顺序错误就把它们交换过来。遍历数列的工作是重复进行的，直到没有再需要交换的元素为止。
相邻元素两两比较，将较大的元素逐步浮到数组末端。

2. 算法步骤
- 比较相邻的元素。如果第一个比第二个大，就交换它们两个；
- 对每一对相邻元素做同样的工作，从开始第一对到结尾的最后一对。这步做完后，最后的元素会是最大的数；
- 针对所有的元素重复以上的步骤，除了最后一个；
- 持续每次对越来越少的元素重复上面的步骤，直到没有任何一对数字需要比较。

3. 算法特性分析
- 时间复杂度：O(n^2)，存在大量无意义比较和交换。
- 空间复杂度：O(1)，不需要额外的空间。
- 稳定性：稳定排序。在交换过程中，相同元素的相对位置不会发生改变。
- 适用场景：适用于小规模数据的排序。
- 局限性：不适合大规模数据的排序。
*/
func BubbleSort(data Interface) {
	for i := 0; i < data.Len(); i++ {
		for j := 0; j < data.Len()-i-1; j++ {
			if data.Less(j+1, j) {
				data.Swap(j, j+1)
			}
		}
	}
}

/*
1. 什么是选择排序？
选择排序是一种简单的排序算法，它的工作原理是每次从待排序的数据元素中选出最小（或最大）的一个元素，存放在序列的起始位置，直到全部待排序的数据元素排完。
每次在未排序区间找到最小值，放到已排序区间的末尾。

2. 算法步骤
- 在未排序序列中找到最小（大）元素，存放到排序序列的起始位置
- 从剩余未排序元素中继续寻找最小（大）元素，然后放到已排序序列的末尾
- 重复第二步，直到所有元素均排序完毕

3. 算法特性分析
- 时间复杂度：O(n^2)，交换次数最小(n-1次)。
- 空间复杂度：O(1)，不需要额外的空间。
- 稳定性：不稳定排序。在交换过程中，相同元素的相对位置可能会发生改变。
- 适用场景：适用于小规模数据的排序，对交换操作极其敏感场景。
- 局限性：不适合大规模数据的排序。
*/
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

/*
1. 什么是插入排序？
插入排序是一种简单的排序算法，它的工作原理是通过构建有序序列，对于未排序数据，在已排序序列中从后向前扫描，找到相应位置并插入。
将未排序区的元素逐一插入到已排序区的正确位置。

2. 算法步骤
- 从第一个元素开始，该元素可以认为已经被排序
- 取出下一个元素，在已经排序的元素序列中从后向前扫描
- 如果该元素（已排序）大于新元素，将该元素移到下一位置
- 重复步骤3，直到找到已排序的元素小于或等于新元素的位置
- 将新元素插入到该位置后
- 重复步骤2~5

3. 算法特性分析
- 时间复杂度：O(n^2)，在数据量少或几乎有序时效率极高。
- 空间复杂度：O(1)，不需要额外的空间。
- 稳定性：稳定排序。在插入过程中，相同元素的相对位置不会发生改变。
- 适用场景：适用于小规模数据的排序，部分有序的数组，在线排序。
- 局限性：不适合大规模数据的排序。
*/
func InsertionSort(data Interface) {
	insertionSort(data, 0, data.Len()-1)
}

// 排序 data[a:b]
func insertionSort(data Interface, a, b int) {
	for i := a + 1; i <= b; i++ {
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

/*
1. 什么是希尔排序？
希尔排序是一种基于插入排序的改进算法。它通过将数组分成多个子序列，对每个子序列进行插入排序，然后逐渐减小子序列的长度，直到整个数组有序。
插入排序的改进版。按某个增量分组进行插入排序，逐步缩小增量直到为 1。

2. 算法步骤
- 分组：将数组分成多个子序列，每个子序列的长度逐渐减小。
- 插入排序：对每个子序列进行插入排序。
- 合并：将所有有序的子数组合并成一个有序的数组。

3. 算法特性分析
- 时间复杂度：O(n^(3/2))，中等规模数据下表现良好，依赖于增量序列的选择（如希尔增量、Sedgewick 增量等），分析较复杂。。
- 空间复杂度：O(1)，不需要额外的空间。
- 稳定性：不稳定排序。在分组过程中，相同元素的相对位置可能会发生改变。
- 适用场景：中等规模数据（几千到几万）；对空间要求严格（不能使用额外内存）的场景。
- 局限性：不稳定；大规模数据下依然不如O(nlog_n)级别的快排和归并；增量序列难以确定最优解。
*/
func ShellSort(data Interface) {
	n := data.Len()
	// 2的幂次方减1
	for gap := 1<<bits.Len(uint(n)) - 1; gap > 0; gap >>= 1 {
		for i := gap; i < n; i++ {
			for j := i; j >= gap && data.Less(j, j-gap); j -= gap {
				data.Swap(j, j-gap)
			}
		}
	}
}

/*
1. 什么是堆排序？
堆排序是一种基于堆数据结构的排序算法。它将数组构建成一个最大堆，然后依次将堆顶元素（即最大元素）与堆的最后一个元素交换，然后重新调整堆，直到堆为空。
将数组构建成最大堆/最小堆，不断将堆顶元素与末尾元素交换并调整堆。

2. 算法步骤
- 构建堆：将数组构建成一个最大堆。
- 排序：依次将堆顶元素与堆的最后一个元素交换，然后重新调整堆，直到堆为空。

3. 算法特性分析
- 时间复杂度：严格O(nlogn)。
- 空间复杂度：O(1)，不需要额外的空间。
- 稳定性：不稳定排序。缓存极不友好。
- 适用场景：对空间要求极苛刻的 O(nlogn) 排序场景；Top-K 问题（只排序前 K 个最大/最小元素，不需要完整排序）。
- 局限性：由于缓存不友好，实际性能不如快排；实现相对复杂。
*/
func HeapSort(data Interface) {
	// build heap
	for i := data.Len()/2 - 1; i >= 0; i-- {
		down(data, i, data.Len())
	}
	// 最后data[0]不用排，所以边界i>0就行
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

/*
1. 什么是归并排序？
归并排序是一种分而治之的排序算法。它将数组分成两半，分别对每一半进行排序，然后将两个有序的子数组合并成一个有序的数组。
分治法。将数组不断对半拆分，拆到单个元素后再两两有序合并。

2. 算法步骤
- 分解：将数组分成两半。
- 解决：递归地对每一半进行归并排序。
- 合并：将两个有序的子数组合并成一个有序的数组。

3. 算法特性分析
- 时间复杂度：严格为O(nlogn)。
- 空间复杂度：O(n)，需要额外的临时数组来存储合并过程中的中间结果。
- 稳定性：稳定排序。在合并两个有序子数组时，相同元素的相对位置不会发生改变。
- 适用场景：需要稳定排序的大规模数据；大数据量无法全部装入内存的外部排序；链表排序（链表归并可做到 O(1) 额外空间）。
- 局限性：空间开销大；在小数据量下由于递归和空间分配的开销，不如插入排序快。
*/
func MergeSort(data Interface) {
	mSort(data, 0, data.Len()-1)
}

// 排序 data[a:b]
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

/*
快速排序是一种分而治之的排序算法。它通过选择一个基准元素，将数组分为两部分，一部分小于基准元素，一部分大于基准元素，然后递归地对这两部分进行快速排序。
分治法。选取基准，将比基准小的放左边，大的放右边，递归处理左右子区间。

算法步骤：
1. 选择基准元素：可以选择数组的第一个元素、最后一个元素、中间元素或者随机元素作为基准元素。
2. 分区操作：将数组分为两部分，一部分小于基准元素，一部分大于基准元素。这一步可以通过双指针实现。
3. 递归排序：递归地对小于基准元素的部分和大于基准元素的部分进行快速排序。
4. 合并结果：将排序后的两部分合并，得到最终的有序数组。

算法特性分析：
1. 时间复杂度：平均情况下为O(nlogn)，最坏情况下为O(n^2)。快速排序的时间复杂度与基准元素的选择和分区策略有关，最坏情况下为O(n^2)。
2. 空间复杂度：O(logn)，递归调用栈的深度为O(logn)。
3. 稳定性：不稳定排序。在分区操作中，相同元素的相对位置可能会发生改变。
4. 适用场景：大规模、随机分布的数据；内存受限的场景；绝大多数语言标准库的默认排序底层实现。
5. 局限性：基准元素的选择和分区策略对算法的性能有较大影响。如果基准元素选择不当，可能会导致算法性能下降。
*/
func QuickSort(data Interface) {
	quicksort(data, 0, data.Len()-1)
}

// 排序 data[a:b]
func quicksort(data Interface, a, b int) {
	var cutoff = 0
	if b-a <= cutoff {
		insertionSort(data, a, b)
		return
	}
	p := partition(data, a, b)
	// 递归排序[a,i)和(i+1,b]
	quicksort(data, a, p)
	quicksort(data, p+1, b)
}

// partition data[a:i,i+1:b]
func partition(data Interface, a, b int) int {
	pivot := median(data, a, (a+b)/2, b) // choose pivot
	data.Swap(pivot, b)                  // move pivot to end
	pivot = b                            // pivot index
	i := a
	j := b - 1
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
	// m1,m2,m3 大小未知
	if data.Less(b, a) {
		data.Swap(a, b)
	}
	// m1 < m2
	if data.Less(c, b) {
		data.Swap(b, c)
	}
	// m1,m2 < m3
	if data.Less(b, a) {
		data.Swap(a, b)
	}
	// m1 < m2 < m3
	return b
}
