package set

import (
	"errors"
	"fmt"
	"math/bits"
)

// VEBTree 表示 van Emde Boas 树的结构
type VEBTree struct {
	universeSize int        // 全域大小 U (必须是2的次幂)
	clusterCount int        // 簇的数量 (上平方根)
	clusterSize  int        // 每个簇的大小 (下平方根)
	highShift    int        // 提取高位的位移量: log2(clusterSize)
	lowMask      int        // 提取低位的掩码: clusterSize - 1
	min          int        // 当前树中的最小值 (-1 表示为空)
	max          int        // 当前树中的最大值 (-1 表示为空)
	summary      *VEBTree   // 摘要树 (全域大小为 clusterCount)
	clusters     []*VEBTree // 簇数组 (每个簇的大小为 clusterSize)
}

// NewVEBTree 初始化一个vEB树，要求 size 必须是 2 的次幂
func NewVEBTree(size int) *VEBTree {
	size = UpPow2(size)
	t := &VEBTree{}
	t.Init(size)
	return t
}

// 将 size 转换为大于等于 size 的最小 2 的次幂
func UpPow2(size int) int {
	return 1 << bits.Len(uint(size))
}

func (t *VEBTree) Init(size int) {
	if size < 2 {
		panic(errors.New("universe size must be >= 2"))
	}
	// 检查是否为 2 的次幂
	if (size & (size - 1)) != 0 {
		panic(errors.New("universe size must be a power of 2"))
	}

	// 基础情况
	if size == 2 {
		t.universeSize = 2
		t.clusterCount = 0
		t.clusterSize = 0
		t.min = -1
		t.max = -1
		return
	}

	// 计算 log2(size)
	// 例如 size = 8 (2^3)，bits.Len(8) = 4, 4 - 1 = 3
	log2U := bits.Len(uint(size)) - 1

	// 计算高位位移量和低位掩码
	// 如果 log2U 是偶数 (如 4)，位移为 2，簇大小和簇数量都是 2^2 = 4
	// 如果 log2U 是奇数 (如 3)，位移为 1 (向下取整)，簇大小为 2^1 = 2，簇数量为 2^2 = 4 (向上取整)
	highShift := log2U >> 1
	clusterSize := 1 << highShift            // 下平方根
	clusterCount := 1 << (log2U - highShift) // 上平方根

	// 初始化树
	t.universeSize = size
	t.clusterCount = clusterCount
	t.clusterSize = clusterSize
	t.highShift = highShift
	t.lowMask = clusterSize - 1
	t.min = -1
	t.max = -1
	t.summary = nil
	t.clusters = nil
}

// high 计算 x 的高位（簇号）
func (t *VEBTree) high(x int) int {
	return x >> t.highShift
}

// low 计算 x 的低位（簇内偏移）
func (t *VEBTree) low(x int) int {
	return x & t.lowMask
}

// index 根据簇号和偏移生成原始值
func (t *VEBTree) index(cluster, offset int) int {
	return (cluster << t.highShift) | offset
}

// Insert 向vEB树中插入元素
func (t *VEBTree) Insert(x int) {
	if x < 0 || x >= t.universeSize {
		panic(fmt.Sprintf("Value %d out of universe bounds [0, %d)", x, t.universeSize))
	}

	// 如果树为空，直接设置 min 和 max
	if t.min == -1 {
		t.min = x
		t.max = x
		return
	}

	// 如果 x 比当前 min 还小，交换它们
	if x < t.min {
		x, t.min = t.min, x
	}

	// 递归基：大小为2的树不需要继续分裂
	if t.universeSize > 2 {
		hi := t.high(x)
		lo := t.low(x)

		// 彻底的懒加载：如果 clusters 切片为空，则按需创建
		if t.clusters == nil {
			t.clusters = make([]*VEBTree, t.clusterCount)
		}
		// 如果摘要树为空，则按需创建 (注意：summary的大小是上平方根 clusterCount)
		if t.summary == nil {
			t.summary = NewVEBTree(t.clusterCount)
		}

		// 如果对应的簇不存在，则创建它 (注意：每个簇的大小是下平方根 clusterSize)
		if t.clusters[hi] == nil {
			t.clusters[hi] = NewVEBTree(t.clusterSize)
		}

		// 如果该簇原本为空
		if t.clusters[hi].min == -1 {
			t.summary.Insert(hi)
			t.clusters[hi].min = lo
			t.clusters[hi].max = lo
		} else {
			// 该簇非空，递归插入
			t.clusters[hi].Insert(lo)
		}
	}

	// 更新 max
	if x > t.max {
		t.max = x
	}
}

// Delete 从vEB树中删除元素 x
func (t *VEBTree) Delete(x int) {
	if x < 0 || x >= t.universeSize || t.min == -1 {
		return // 元素不在范围内或树为空
	}

	if t.min == t.max {
		// 只有一个元素的情况
		if t.min == x {
			t.min = -1
			t.max = -1
		}
		return
	}

	if t.universeSize == 2 {
		// 大小为2的树，删除其中一个元素
		if x == 0 {
			t.min = 1
		} else {
			t.min = 0
		}
		t.max = t.min
		return
	}

	if x == t.min {
		// 如果删除的是最小值，需要从摘要树中找到下一个最小值来替换它
		firstCluster := t.summary.min
		if firstCluster == -1 {
			// 除了min外没有其他元素了（理论上前面已经处理，这里是安全检查）
			t.min = -1
			t.max = -1
			return
		}
		// 用第一个非空簇的最小值替换当前的min
		x = t.index(firstCluster, t.clusters[firstCluster].min)
		t.min = x
	}

	// 递归在对应的簇中删除 x
	hi := t.high(x)
	lo := t.low(x)
	if t.clusters[hi] != nil {
		t.clusters[hi].Delete(lo)

		// 如果删除后簇变空了，需要在摘要树中也删除该簇
		if t.clusters[hi].min == -1 {
			t.summary.Delete(hi)

			// 如果删除的恰好是最大值，需要重新寻找最大值
			if x == t.max {
				sumMax := t.summary.max
				if sumMax == -1 {
					t.max = t.min // 只剩min一个元素了
				} else {
					t.max = t.index(sumMax, t.clusters[sumMax].max)
				}
			}
		} else if x == t.max {
			// 如果删除的是最大值，但簇没空，更新当前树的最大值为该簇的新最大值
			t.max = t.index(hi, t.clusters[hi].max)
		}
	}
}

// Contains 判断元素是否在树中
func (t *VEBTree) Contains(x int) bool {
	if x < 0 || x >= t.universeSize {
		return false
	}
	if x == t.min || x == t.max {
		return true
	}
	if t.universeSize == 2 {
		return false
	}

	hi := t.high(x)
	// 如果切片为空或对应簇未懒加载，说明肯定不存在
	if t.clusters == nil || t.clusters[hi] == nil {
		return false
	}
	return t.clusters[hi].Contains(t.low(x))
}

// Predecessor 查找严格小于 x 的最大元素
// 如果存在前驱，返回该元素的值；如果不存在（x比最小值还小），返回 -1
func (t *VEBTree) Predecessor(x int) int {
	if x < 0 || x >= t.universeSize {
		return -1
	}

	// 基础情况：全域大小为 2
	if t.universeSize == 2 {
		// 如果 x 是 1，且树中包含 0，那么 0 就是前驱
		if x == 1 && t.min == 0 {
			return 0
		}
		return -1
	}

	// 优化1：如果 x 比当前树的最大值还要大，那么最大值就是它的前驱
	if t.max != -1 && x > t.max {
		return t.max
	}

	// 优化2：如果 x 比当前树的最小值还要小或等于，那么在这个树里没有前驱
	if t.min != -1 && x <= t.min {
		return -1
	}

	hi := t.high(x)
	lo := t.low(x)

	// 如果对应的簇存在，且当前簇中存在比 lo 更小的元素
	if t.clusters != nil && t.clusters[hi] != nil {
		minInCluster := t.clusters[hi].min
		if minInCluster != -1 && lo > minInCluster {
			// 前驱就在当前簇内，递归查找
			offset := t.clusters[hi].Predecessor(lo)
			return t.index(hi, offset)
		}
	}

	// 如果当前簇内没有前驱，那么前驱一定在之前的某个非空簇中
	// 需要在摘要树中查找小于 hi 的最大簇号
	if t.summary != nil {
		predCluster := t.summary.Predecessor(hi)
		if predCluster != -1 {
			// 找到了前一个非空簇，返回该簇的最大值
			offset := t.clusters[predCluster].max
			return t.index(predCluster, offset)
		}
	}

	return -1 // 没有找到前驱
}

// Successor 查找严格大于 x 的最小元素
// 如果存在后继，返回该元素的值；如果不存在，返回 -1
func (t *VEBTree) Successor(x int) int {
	if x < -1 || x >= t.universeSize {
		return -1
	}

	// 基础情况：全域大小为 2
	if t.universeSize == 2 {
		if x == 0 && t.max == 1 {
			return 1
		}
		return -1
	}

	// 优化1：如果 x 比当前树的最小值还要小，那么最小值就是它的后继
	if t.min != -1 && x < t.min {
		return t.min
	}

	hi := t.high(x)
	lo := t.low(x)

	// 如果簇存在，且当前簇中存在比 lo 更大的元素
	if t.clusters != nil && t.clusters[hi] != nil {
		maxInCluster := t.clusters[hi].max
		if maxInCluster != -1 && lo < maxInCluster {
			// 后继在当前簇内，递归查找
			offset := t.clusters[hi].Successor(lo)
			return t.index(hi, offset)
		}
	}

	// 后继在其他簇中，需要在摘要树中找大于 hi 的最小簇号
	if t.summary != nil {
		succCluster := t.summary.Successor(hi)
		if succCluster != -1 {
			// 找到了下一个非空簇，返回该簇的最小值
			offset := t.clusters[succCluster].min
			return t.index(succCluster, offset)
		}
	}

	return -1 // 没有后继
}

// --- 1. 并集 ---
// 将 other 树中的所有元素插入到当前树 中。
// 优化：我们总是遍历元素较少的树，将其插入到较大的树中，以减少操作次数。
func (t *VEBTree) Union(other *VEBTree) {
	if other == nil || other.min == -1 {
		return
	}
	// 递归遍历 other 树并插入到 t 中
	unionHelper(t, other)
}

func unionHelper(target *VEBTree, source *VEBTree) {
	if source == nil || source.min == -1 {
		return
	}
	// 插入 source 的最小值
	target.Insert(source.min)

	if source.universeSize == 2 {
		if source.max != source.min {
			target.Insert(source.max)
		}
		return
	}

	// 遍历所有非空簇
	if source.summary != nil {
		// 遍历 source 的 summary 树，找到所有非空簇
		clusterIdx := source.summary.min
		for clusterIdx != -1 {
			unionHelper(target, source.clusters[clusterIdx])
			// 找下一个非空簇
			if source.summary.universeSize > 2 {
				clusterIdx = source.summary.Successor(clusterIdx)
			} else {
				if clusterIdx == 0 && source.summary.max == 1 {
					clusterIdx = 1
				} else {
					clusterIdx = -1
				}
			}
		}
	}
}

// --- 2. 差集 ---
// 从当前树 中删除 other 树中存在的所有元素。
func (t *VEBTree) Subtract(other *VEBTree) {
	if other == nil || other.min == -1 {
		return
	}
	subtractHelper(t, other)
}

func subtractHelper(target *VEBTree, source *VEBTree) {
	if source == nil || source.min == -1 {
		return
	}
	// 删除 source 中的元素
	target.Delete(source.min)

	if source.universeSize == 2 {
		if source.max != source.min {
			target.Delete(source.max)
		}
		return
	}

	if source.summary != nil {
		clusterIdx := source.summary.min
		for clusterIdx != -1 {
			subtractHelper(target, source.clusters[clusterIdx])
			if source.summary.universeSize > 2 {
				clusterIdx = source.summary.Successor(clusterIdx)
			} else {
				if clusterIdx == 0 && source.summary.max == 1 {
					clusterIdx = 1
				} else {
					clusterIdx = -1
				}
			}
		}
	}
}

// --- 3. 交集 ---
// 交集可以通过公式转换：A ∩ B = A - (A - B)
// 所以我们只需要复用差集的逻辑即可。
func (t *VEBTree) Intersect(other *VEBTree) {
	if other == nil || other.min == -1 {
		// 如果 other 为空，交集为空，清空当前树
		t.min = -1
		t.max = -1
		t.clusters = nil
		t.summary = nil
		return
	}

	// 复制一份 other 的副本，避免修改原树
	otherCopy := other.Clone()
	// otherCopy = otherCopy - t (即 B - A)
	otherCopy.Subtract(t)
	// t = t - otherCopy (即 A - (B - A) = A ∩ B)
	t.Subtract(otherCopy)
}

// --- 4. 补集 ---
// 补集是针对全域 U 的。我们需要生成所有不在树中的元素。
func (t *VEBTree) Complement() *VEBTree {
	result := NewVEBTree(t.universeSize)
	// 遍历 0 到 U-1，如果不在 t 中，就插入 result
	complementHelper(t, result, 0, t.universeSize-1)
	return result
}

func complementHelper(source *VEBTree, target *VEBTree, start, end int) {
	if start > end {
		return
	}

	// 如果 source 为空，说明 start 到 end 全部是补集元素
	if source == nil || source.min == -1 {
		for i := start; i <= end; i++ {
			target.Insert(i)
		}
		return
	}

	// 如果 source 的最小值大于 start，说明 start 到 min-1 都是补集
	if source.min > start {
		for i := start; i < source.min; i++ {
			target.Insert(i)
		}
	}

	// 如果 source 的最大值小于 end，说明 max+1 到 end 都是补集
	if source.max < end {
		for i := source.max + 1; i <= end; i++ {
			target.Insert(i)
		}
	}

	// 递归处理中间的非空簇间隙
	if source.universeSize > 2 && source.summary != nil {
		clusterIdx := source.summary.min
		for clusterIdx != -1 {
			clusterStart := clusterIdx * source.clusterSize
			clusterEnd := clusterStart + source.clusterSize - 1

			// 限制在当前递归的 start-end 范围内
			actualStart := max(clusterStart, start)
			actualEnd := min(clusterEnd, end)

			if actualStart <= actualEnd {
				complementHelper(source.clusters[clusterIdx], target, actualStart, actualEnd)
			}

			// 找下一个非空簇，并处理两个簇之间的间隙
			var nextClusterIdx int
			if source.summary.universeSize > 2 {
				nextClusterIdx = source.summary.Successor(clusterIdx)
			} else {
				if clusterIdx == 0 && source.summary.max == 1 {
					nextClusterIdx = 1
				} else {
					nextClusterIdx = -1
				}
			}

			if nextClusterIdx != -1 {
				// 处理当前簇结束到下一个簇开始之间的间隙
				gapStart := clusterEnd + 1
				gapEnd := nextClusterIdx*source.clusterSize - 1
				actualGapStart := max(gapStart, start)
				actualGapEnd := min(gapEnd, end)

				if actualGapStart <= actualGapEnd {
					for i := actualGapStart; i <= actualGapEnd; i++ {
						target.Insert(i)
					}
				}
			}
			clusterIdx = nextClusterIdx
		}
	}
}

// --- 辅助方法 ---

// Clone 克隆一棵vEB树（深拷贝）
func (t *VEBTree) Clone() *VEBTree {
	if t == nil {
		return nil
	}
	newTree := &VEBTree{
		universeSize: t.universeSize,
		clusterCount: t.clusterCount,
		clusterSize:  t.clusterSize,
		highShift:    t.highShift,
		lowMask:      t.lowMask,
		min:          t.min,
		max:          t.max,
	}
	if t.summary != nil {
		newTree.summary = t.summary.Clone()
	}
	if t.clusters != nil {
		newTree.clusters = make([]*VEBTree, len(t.clusters))
		for i, c := range t.clusters {
			newTree.clusters[i] = c.Clone()
		}
	}
	return newTree
}

func main() {
	// 测试奇数幂：全域大小为 8 (2^3)
	// 下平方根 = 2 (簇大小为2)，上平方根 = 4 (簇数量为4)
	fmt.Println("=== 测试 U = 8 (奇数幂 2^3) ===")
	veb8 := NewVEBTree(8)

	veb8.Insert(0)
	veb8.Insert(3)
	veb8.Insert(7)

	fmt.Printf("Contains 3: %v\n", veb8.Contains(3))      // 期望: true
	fmt.Printf("Successor of 3: %d\n", veb8.Successor(3)) // 期望: 7
	fmt.Printf("Successor of 0: %d\n", veb8.Successor(0)) // 期望: 3

	// 测试偶数幂：全域大小为 65536 (2^16)
	fmt.Println("\n=== 测试 U = 65536 (偶数幂 2^16) ===")
	veb := NewVEBTree(65536)

	data := []int{5, 10, 100, 1000, 65535}
	for _, v := range data {
		veb.Insert(v)
	}

	fmt.Printf("Contains 10: %v\n", veb.Contains(10))          // 期望: true
	fmt.Printf("Successor of 10: %d\n", veb.Successor(10))     // 期望: 100
	fmt.Printf("Successor of 1000: %d\n", veb.Successor(1000)) // 期望: 65535
}
func main1() {
	// 创建两棵全域大小为 16 的树
	treeA := NewVEBTree(16)
	treeB := NewVEBTree(16)

	// A = {1, 2, 5, 7, 10, 15}
	for _, v := range []int{1, 2, 5, 7, 10, 15} {
		treeA.Insert(v)
	}
	// B = {2, 5, 8, 10, 12}
	for _, v := range []int{2, 5, 8, 10, 12} {
		treeB.Insert(v)
	}

	fmt.Println("=== 初始状态 ===")
	fmt.Println("A 包含 1:", treeA.Contains(1), "15:", treeA.Contains(15))
	fmt.Println("B 包含 8:", treeB.Contains(8), "12:", treeB.Contains(12))

	// 1. 并集 A ∪ B
	unionTree := NewVEBTree(16)
	for _, v := range []int{1, 2, 5, 7, 10, 15} {
		unionTree.Insert(v)
	}
	unionTree.Union(treeB)
	fmt.Println("\n=== 并集 A ∪ B ===")
	fmt.Println("包含 8:", unionTree.Contains(8))   // true
	fmt.Println("包含 15:", unionTree.Contains(15)) // true
	fmt.Println("不包含 0:", unionTree.Contains(0))  // false

	// 2. 差集 A - B
	subTree := NewVEBTree(16)
	for _, v := range []int{1, 2, 5, 7, 10, 15} {
		subTree.Insert(v)
	}
	subTree.Subtract(treeB)
	fmt.Println("\n=== 差集 A - B ===")
	fmt.Println("包含 1:", subTree.Contains(1))   // true
	fmt.Println("包含 2:", subTree.Contains(2))   // false (被B删除了)
	fmt.Println("包含 10:", subTree.Contains(10)) // false (被B删除了)

	// 3. 交集 A ∩ B
	interTree := NewVEBTree(16)
	for _, v := range []int{1, 2, 5, 7, 10, 15} {
		interTree.Insert(v)
	}
	interTree.Intersect(treeB)
	fmt.Println("\n=== 交集 A ∩ B ===")
	fmt.Println("包含 2:", interTree.Contains(2)) // true
	fmt.Println("包含 5:", interTree.Contains(5)) // true
	fmt.Println("包含 1:", interTree.Contains(1)) // false
	fmt.Println("包含 8:", interTree.Contains(8)) // false

	// 4. 补集 ~A (全域 0-15)
	compTree := treeA.Complement()
	fmt.Println("\n=== 补集 ~A ===")
	fmt.Println("包含 0:", compTree.Contains(0))   // true
	fmt.Println("包含 3:", compTree.Contains(3))   // true
	fmt.Println("包含 1:", compTree.Contains(1))   // false (A中有1)
	fmt.Println("包含 15:", compTree.Contains(15)) // false (A中有15)
}
func main3() {
	veb := NewVEBTree(16)
	// 插入数据: 2, 5, 9, 14
	for _, v := range []int{2, 5, 9, 14} {
		veb.Insert(v)
	}

	fmt.Println("--- 后继测试 ---")
	fmt.Printf("Successor(5): %d (期望: 9)\n", veb.Successor(5))
	fmt.Printf("Successor(10): %d (期望: 14)\n", veb.Successor(10))
	fmt.Printf("Successor(14): %d (期望: -1)\n", veb.Successor(14))

	fmt.Println("\n--- 前驱测试 ---")
	fmt.Printf("Predecessor(5): %d (期望: 2)\n", veb.Predecessor(5))
	fmt.Printf("Predecessor(10): %d (期望: 9)\n", veb.Predecessor(10))
	fmt.Printf("Predecessor(2): %d (期望: -1)\n", veb.Predecessor(2))

	// 测试超出范围的快速路径
	fmt.Printf("Predecessor(15): %d (期望: 14)\n", veb.Predecessor(15))
}
