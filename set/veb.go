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
	t := &VEBTree{}
	t.Init(size)
	return t
}

// UpPow2 将 size 转换为大于等于 size 的最小 2 的次幂
func UpPow2(size int) int {
	if size <= 1 {
		return 1
	}
	return 1 << bits.Len(uint(size-1))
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
		// 如果树原本只有一个元素，交换后 max 也必须更新为新的 min
		if t.min == t.max {
			t.max = t.min
		}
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
		return
	}

	if t.min == t.max {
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
					// 只剩min一个元素了
					t.max = t.min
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
			if offset == -1 {
				offset = minInCluster
			}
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

	return t.min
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
	// 没有后继
	return -1
}

// --- 辅助方法 ---

// Elements 将树中的所有元素按升序提取到一个切片中
// 利用 Successor 进行全树遍历，逻辑极其健壮
func (t *VEBTree) Elements() []int {
	if t.min == -1 {
		return []int{}
	}
	result := []int{t.min}
	curr := t.min
	for {
		next := t.Successor(curr)
		if next == -1 {
			break
		}
		result = append(result, next)
		curr = next
	}
	return result
}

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

// --- 纯函数形式的集合运算 ---

// Union 返回两个集合的并集，返回一个全新的树
func Union(a, b *VEBTree) *VEBTree {
	if a == nil {
		a = NewVEBTree(2)
	}
	result := NewVEBTree(a.universeSize)

	// 提取 a 和 b 的所有元素，插入到新树中
	for _, v := range a.Elements() {
		result.Insert(v)
	}
	if b != nil {
		for _, v := range b.Elements() {
			result.Insert(v)
		}
	}
	return result
}

// Intersect 返回两个集合的交集，返回一个全新的树
func Intersect(a, b *VEBTree) *VEBTree {
	if a == nil || b == nil {
		return NewVEBTree(2)
	}
	result := NewVEBTree(a.universeSize)

	// 遍历元素较少的集合，在另一个集合中查找
	var base, other *VEBTree
	if len(a.Elements()) < len(b.Elements()) {
		base, other = a, b
	} else {
		base, other = b, a
	}

	for _, v := range base.Elements() {
		if other.Contains(v) {
			result.Insert(v)
		}
	}
	return result
}

// Subtract 返回集合 a 减去集合 b 的差集，返回一个全新的树
func Subtract(a, b *VEBTree) *VEBTree {
	if a == nil {
		return NewVEBTree(2)
	}
	result := a.Clone() // 先拷贝 a，避免修改原树
	if b != nil {
		for _, v := range b.Elements() {
			result.Delete(v) // 从拷贝的树中删除 b 的元素
		}
	}
	return result
}

// Complement 返回集合 a 相对于其全域 U 的补集，返回一个全新的树
func Complement(a *VEBTree) *VEBTree {
	if a == nil {
		a = NewVEBTree(2)
	}
	result := NewVEBTree(a.universeSize)

	// 遍历全域 0 到 U-1，如果不在 a 中，就插入补集树
	for i := 0; i < a.universeSize; i++ {
		if !a.Contains(i) {
			result.Insert(i)
		}
	}
	return result
}

// --- 测试用例 ---
/*
func main() {
	treeA := NewVEBTree(16)
	for _, v := range []int{1, 2, 5, 7, 10, 15} {
		treeA.Insert(v)
	}

	treeB := NewVEBTree(16)
	for _, v := range []int{2, 5, 8, 10, 12} {
		treeB.Insert(v)
	}

	c := Union(treeA, treeB)
	fmt.Println("Union:", c.Elements()) // 期望: [1 2 5 7 8 10 12 15]

	c = Intersect(treeA, treeB)
	fmt.Println("Intersect:", c.Elements()) // 期望: [2 5 10]

	c = Subtract(treeA, treeB)
	fmt.Println("Subtract:", c.Elements()) // 期望: [1 7 15]

	c = Complement(treeA)
	fmt.Println("Complement:", c.Elements()) // 期望: [0 3 4 6 8 9 11 12 13 14]
}
*/
