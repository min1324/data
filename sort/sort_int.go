package data

import (
	"math/bits"
	"sort"

	"golang.org/x/exp/constraints"
)

// 整数类型排序

/*
1. 什么是归并排序？
归并排序是一种分而治之的排序算法。它将数组分成两半，分别对每一半进行排序，然后将两个有序的子数组合并成一个有序的数组。

2. 算法步骤
- 分解：将数组分成两半。
- 解决：递归地对每一半进行归并排序。
- 合并：将两个有序的子数组合并成一个有序的数组。
3. 算法特性分析
- 时间复杂度：O(nlogn)，其中n是数组长度。归并排序的时间复杂度与数组的长度和分治策略有关，最坏情况下为O(nlogn)。
- 空间复杂度：O(n)，需要额外的临时数组来存储合并过程中的中间结果。
- 稳定性：稳定排序。在合并两个有序子数组时，相同元素的相对位置不会发生改变。
- 适用场景：适用于各种整数排序，且适用于大数据量的排序。
- 局限性：需要额外的空间来存储临时数组，空间复杂度较高。不适合链表等数据结构。
*/
func MergeSortInt[E ~[]T, T constraints.Integer](data E) {
	tmp := make(E, len(data))
	mSortInt(data, tmp, 0, len(data)-1)
}

// 归并排序,[left,right]
func mSortInt[E ~[]T, T constraints.Integer](data, tmp E, left, right int) {
	if left >= right {
		return
	}
	center := (left + right) / 2
	mSortInt(data, tmp, left, center)
	mSortInt(data, tmp, center+1, right)
	mergeInt(data, tmp, left, center, right)
}

func mergeInt[E ~[]T, T constraints.Integer](data, tmp E, left, center, right int) {
	i, j := left, center+1
	k := left
	for i <= center && j <= right {
		if data[i] <= data[j] {
			tmp[k] = data[i]
			i++
		} else {
			tmp[k] = data[j]
			j++
		}
		k++
	}
	// 左侧剩余，直接复制到对应位置
	if i <= center {
		copy(data[k:right+1], data[i:center+1])
	}
	// 右侧剩余,已经是对的位置,无需复制
	// 将tmp复制回data
	copy(data[left:k], tmp[left:k])

	// for i <= center {
	// 	tmp[k] = data[i]
	// 	i++
	// 	k++
	// }
	// for j <= right {
	// 	tmp[k] = data[j]
	// 	j++
	// 	k++
	// }
	// 将临时数组复制到原数组
	// for i := left; i <= right; i++ {
	// 	data[i] = tmp[i]
	// }
}

/*
1. 什么是计数排序？
计数排序是一种非比较的排序算法。它的核心思想是：对于一个输入数组中的每一个元素 x，确定小于 x 的元素个数，这样就可以直接把 x 放到它在输出数组中的正确位置上。

2. 算法步骤
- 找最大值和最小值：遍历数组，找出最大值 max_val 和最小值 min_val。
- 创建计数数组：创建一个大小为 max_val - min_val + 1 的数组 count，用于统计每个元素出现的次数。
- 统计频率：遍历输入数组，将每个元素的值作为 count 数组的索引，对应的计数值加 1。
- 计算累加和（前缀和）：对 count 数组进行累加，此时 count[i] 表示在原数组中，小于等于 i + min_val 的元素个数。
- 反向填充目标数组：反向遍历原数组，根据 count 数组中的累加值，将元素放入正确的位置，并将该位置的 count 值减 1。
- 回填原数组：将排好序的目标数组复制回原数组。
3. 算法特性分析
- 时间复杂度：O(n+k)，其中n是数组长度，k是数组的取值范围（max_val - min_val + 1）。当k接近n时，时间复杂度近似为O(n)，非常高效。
- 空间复杂度：O(n+k)，需要额外的计数数组和输出数组。
- 稳定性：稳定排序。在反向填充目标数组时，相同元素的相对位置不会发生改变。
- 适用场景：适用于整数排序，且整数范围较小的情况。当整数范围较大时，计数数组的长度会非常大，导致空间复杂度增加。
- 局限性：不适合数据范围极大的情况，因为会消耗巨大的内存。只能处理整数，不能处理浮点数。
*/

// 计数排序，适用于整数排序
func CountingSort[E ~[]T, T constraints.Integer](data E) {
	countingSortInt(data)
}

func countingSortInt[E ~[]T, T constraints.Integer](data E) {
	min, max := data[0], data[0]
	for _, v := range data {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	// 计数数组，长度为最大值-最小值+1
	count := make([]int, max-min+1)
	// 计数
	for _, v := range data {
		count[v-min]++
	}
	// 统计
	for i := 1; i < len(count); i++ {
		count[i] += count[i-1]
	}
	// 排序
	tmp := make(E, len(data))
	for i := len(data) - 1; i >= 0; i-- {
		v := data[i] - min // 计数所用的索引
		count[v]--         // 统计数组先减1，得到排序后的索引
		idx := count[v]    // 排序后的索引
		tmp[idx] = data[i] // 将元素放到对应位置
	}
	copy(data, tmp)
}

/*
1. 什么是基数排序？
基数排序是一种非比较的排序算法。它的核心思想是：将整数按位分割，从最低位开始，依次对每一位进行计数排序，直到最高位为止。这样，每一位上的排序都不会影响其他位的排序，从而实现了全局有序。

2. 算法步骤
- 找最大值：遍历数组，找出最大值 max_val。
- 计算位数：计算 max_val 的位数。
- 从最低位开始，依次对每一位进行计数排序。
- 将排序后的结果复制回原数组。
3. 算法特性分析
- 时间复杂度：O(d*(n+r))，其中d是位数，n是数组长度，r是基数（通常为10）。当d和r都为常数时，时间复杂度近似为O(n)。
- 空间复杂度：O(n+r)，需要额外的计数数组和输出数组。
- 稳定性：稳定排序。在每一位上的计数排序都是稳定的。
- 适用场景：适用于整数排序，尤其是数字范围大但是位数不多的情况。
- 局限性：只能处理整数，不能处理浮点数。负数需要映射到正整数再进行排序。
*/
// 基数排序，适用于整数排序
func RadixSort[E ~[]T, T constraints.Integer](data E) {
	if len(data) <= 1 {
		return
	}
	maxAbs := uint64(0)
	for _, v := range data {
		// 将负数映射到正整数
		uv := uint64(v) ^ (uint64(v) >> 63)
		if uv > maxAbs {
			maxAbs = uv
		}
	}

	// 最高有效位
	n := bits.Len64(maxAbs)
	shift := 0
	tmp := make(E, len(data))
	for n > 0 {
		radixSortInt(data, tmp, shift)
		shift += 4
		n -= 4
	}
}

func radixSortInt[E ~[]T, T constraints.Integer](data, tmp E, shift int) {
	n := len(data)
	if n <= 1 {
		return
	}
	var mask = uint64(15) << shift
	// 计数数组，长度为16
	count := make([]int, 16)
	// 计数
	for _, v := range data {
		uv := uint64(v) ^ (uint64(v) >> 63)
		idx := (uv & mask) >> shift
		count[idx]++
	}
	// 统计
	for i := 1; i < len(count); i++ {
		count[i] += count[i-1]
	}
	// 排序
	for i := len(data) - 1; i >= 0; i-- {
		v := data[i]
		uv := uint64(v) ^ (uint64(v) >> 63)
		idx := (uv & mask) >> shift
		count[idx]--
		tmp[count[idx]] = data[i]
	}
	copy(data, tmp)
}

/*
1. 什么是桶排序？
桶排序是一种非比较的排序算法。它的核心思想是：将输入数据均匀地分配到若干个桶中，然后对每个桶中的数据进行排序，最后将所有桶中的数据依次合并起来。

2. 算法步骤
- 找最大值和最小值：遍历数组，找出最大值 max_val 和最小值 min_val。
- 创建桶：创建一个大小为 max_val - min_val + 1 的数组 bucket，用于存储每个元素。
- 分桶：遍历输入数组，将每个元素放入对应的桶中。
- 桶内排序：对每个桶中的元素进行排序。
- 合并桶：将所有桶中的元素依次合并起来。
3. 算法特性分析
- 时间复杂度：O(n+k)，其中n是数组长度，k是桶的数量。当k接近n时，时间复杂度近似为O(n)。
- 空间复杂度：O(n+k)，需要额外的桶数组和输出数组。
- 稳定性：稳定排序。在桶内排序时，可以使用稳定排序算法。
- 适用场景：适用于整数排序，尤其是数据范围较大但数据分布均匀的情况。
- 局限性：当数据分布不均匀时，可能会导致某些桶中的元素过多，导致排序效率降低。需要根据实际情况选择合适的桶的数量。
*/
// 桶排序，适用于整数排序
func BucketSort[E ~[]T, T constraints.Integer](data E) {
	if len(data) <= 1 {
		return
	}
	max := data[0]
	min := data[0]
	for _, v := range data {
		if v > max {
			max = v
		}
		if v < min {
			min = v
		}
	}
	if max == min {
		return
	}
	n := uint64(max - min + 1)
	maxShift := uint64(bits.Len64(n))                     // n<=2^maxShift
	bLenShift := uint64((maxShift >> 1) + (maxShift & 1)) // 向上取开方,maxShift=2^9,bLenShift = 5
	bNum := 1 << (maxShift - bLenShift)                   // 桶数量

	// 边界保护
	if bNum > 1<<16 {
		bNum = 1 << 16
		bLenShift = maxShift - 16
	}

	// 映射公式: (max-min) <= bLen*bNum, bLen取2的次幂，可以采用位运算
	// 对应 (i-min)&mask = bucketIdx
	bucket := make([]E, bNum)
	for _, v := range data {
		// v-min >=0 ,转换成 uint 进行位移
		idx := uint(v-min) >> bLenShift
		if idx >= uint(bNum) {
			idx = uint(bNum) - 1
		}
		bucket[idx] = append(bucket[idx], v)
	}
	// 桶内排序
	for _, b := range bucket {
		if len(b) > 1 {
			sort.Slice(b, func(i, j int) bool {
				return b[i] < b[j]
			})
		}
	}
	// 合并
	k := 0
	for _, b := range bucket {
		for _, v := range b {
			data[k] = v
			k++
		}
	}
}
