package set

import (
	"math/bits"
)

// Bitset 最高支持 64 个元素的集合
type Bitset[T any] struct {
	u       int    // 全域大小，最大为64
	summery uint64 // 位集,指示cluster中哪些元素存在
	cluster []T    // 实际存储的元素
	// min     int    // 最小值,使用bits.TrailingZeros计算
	// max     int    // 最大值,使用63-bits.LeadingZeros计算
}

// 统一处理 summery 函数

// summery 的 idx 位设置为 1
func (b *Bitset[T]) sumAdd(idx int) {
	b.summery |= 1 << idx
}

// summery 的 idx 位设置为 0
func (b *Bitset[T]) sumDel(idx int) {
	b.summery &^= 1 << idx
}

// 判断 summery 的 idx 位是否为 1
func (b *Bitset[T]) sumHas(idx int) bool {
	return b.summery&(1<<idx) != 0
}

// // NextIdx 返回下一个为 0 的索引,如果没有，则返回 64
// func (b *Bitset[T]) NextIdx() int {
// 	return 64 - bits.LeadingZeros64(b.summery)
// }

// Init 初始化 Bitset，cap 为 [2-64]，如果超出范围，则 panic
func (b *Bitset[T]) Init(cap int) {
	if cap > 64 || cap < 2 {
		panic("cap must be 2-64")
	}
	b.u = cap
	b.cluster = make([]T, b.u)
}

// Cap 返回全集大小
func (b *Bitset[T]) Cap() int {
	return b.u
}

// Len 返回集合中元素的个数
func (b *Bitset[T]) Len() int {
	return bits.OnesCount64(b.summery)
}

// Empty 判断集合是否为空
func (b *Bitset[T]) Empty() bool {
	return b.summery == 0
}

// Min 返回集合中最小的元素的idx，如果集合为空，则返回 -1.
func (b *Bitset[T]) Min() (idx int) {
	if b.Empty() {
		return -1
	}
	return bits.TrailingZeros64(b.summery)
}

// Max 返回集合中最大的元素的idx，如果集合为空，则返回 -1.
func (b *Bitset[T]) Max() (idx int) {
	if b.Empty() {
		return -1
	}
	return (63 - bits.LeadingZeros64(b.summery))
}

// Contains 判断 idx 对应的位是否为 1,表示 idx 对应的元素是否存在
func (b *Bitset[T]) Contains(idx int) bool {
	if idx >= b.u || idx < 0 {
		return false
	}
	return b.sumHas(idx)
}

// Load 返回 idx 对应的值，如果 idx 不存在，则 loaded 返回 false
func (b *Bitset[T]) Load(idx int) (val T, loaded bool) {
	if !b.Contains(idx) {
		return val, false
	}
	return b.cluster[idx], true
}

// Store 将 id 对应的位设置为 1，并存储 val.如果 id 已经存在，则返回 false
// id 为 [0-63]，如果超出范围b.u，则返回 false
func (b *Bitset[T]) Store(idx int, val T) bool {
	if b.Contains(idx) {
		return false
	}
	b.sumAdd(idx)
	b.cluster[idx] = val
	return true
}

// Delete 将 id 对应的位设置为 0，并返回存储的值。如果 id 不存在，则返回 false
// id 为 [0-63]，如果超出范围b.u，则返回 false
func (b *Bitset[T]) Delete(idx int) (old T, loaded bool) {
	if !b.Contains(idx) {
		return old, false
	}
	var zero T
	old = b.cluster[idx]
	b.cluster[idx] = zero
	b.sumDel(idx)
	return old, true
}

// TakeMin 取出集合中最小的元素，并从集合中删除。如果集合为空，则返回 false
func (b *Bitset[T]) TakeMin() (idx int, val T) {
	idx = b.Min()
	if idx < 0 {
		return
	}
	val, _ = b.Delete(idx)
	return idx, val
}

// TakeMax 取出集合中最大的元素，并从集合中删除。如果集合为空，则返回 false
func (b *Bitset[T]) TakeMax() (idx int, val T) {
	idx = b.Max()
	if idx < 0 {
		return
	}
	val, _ = b.Delete(idx)
	return idx, val
}

// Successor 返回第 i 位的后继,不包括 i 位。
// 如果没有，则返回 -1，nil。
func (b *Bitset[T]) Successor(i int) (idx int, val T) {
	if b.Empty() || i < 0 || i >= b.u {
		return -1, val
	}
	// 防止 1<<64 溢出
	if i >= 63 {
		return -1, val
	}
	sum := b.summery
	// 清除 0 到 idx 位,找出 idx 后面的第一个 1
	sum &^= (1 << (i + 1)) - 1
	if sum == 0 {
		return -1, val
	}
	idx = bits.TrailingZeros64(sum)
	return idx, b.cluster[idx]
}

// Predecessor 返回第 i 位的前驱,不包括 i 位。
// 如果没有，则返回 -1，nil。
func (b *Bitset[T]) Predecessor(i int) (idx int, val T) {
	if b.Empty() || i <= 0 || i > b.u {
		return -1, val
	}
	sum := b.summery
	// 清除高位(包括i位)
	if i >= 64 {
		sum = b.summery
	} else {
		sum &^= (1 << i) - 1
	}
	if sum == 0 {
		return -1, val
	}
	idx = 63 - bits.LeadingZeros64(sum)
	return idx, b.cluster[idx]
}

func (b *Bitset[T]) Clone() *Bitset[T] {
	var cp Bitset[T]
	cp.u = b.u
	cp.summery = b.summery
	cp.cluster = make([]T, b.u)
	copy(cp.cluster, b.cluster)
	return &cp
}

// Walk implements [Interface].
func (b *Bitset[T]) Walk(fn func(idx int, val T) bool) {
	iter(b.summery, func(idx int) bool {
		return fn(idx, b.cluster[idx])
	})
}

// iter 对 summery 进行迭代，对每一个 1 的位置，执行 fn 函数
func iter(summery uint64, fn func(idx int) bool) {
	for summery != 0 {
		idx := bits.TrailingZeros64(summery)
		if !fn(idx) {
			return
		}
		// sum >>= shift
		summery &= summery - 1
	}
}

// UnionBitset 求两个集合的并集，返回一个新的集合
// 如果两个集合的 cap 不同，则 panic
func UnionBitset[T any](a, b *Bitset[T]) *Bitset[T] {
	if a.u != b.u {
		panic("cap must be equal")
	}
	// 将 B 合并到 A 中，
	// U = A ∪ B
	// = A + [B - (A ∩ B)]
	cp := a.Clone()
	ANB := a.summery & b.summery // A ∩ B
	sum := b.summery &^ ANB      // B-(A ∩ B)
	iter(sum, func(idx int) bool {
		cp.Store(idx, b.cluster[idx])
		return true
	})
	return cp
}

// IntersectBitset 求两个集合的交集，返回一个新的集合
func IntersectBitset[T any](a, b *Bitset[T]) *Bitset[T] {
	if a.u != b.u {
		panic("cap must be equal")
	}
	// 计算 A 和 B 的交集
	var cp Bitset[T]
	cp.Init(a.u)
	// 计算交集
	sum := a.summery & b.summery
	iter(sum, func(idx int) bool {
		cp.Store(idx, b.cluster[idx])
		return true
	})
	return &cp
}

// DiffBitset 求两个集合的差集，返回一个新的集合
func DifferenceBitset[T any](a, b *Bitset[T]) *Bitset[T] {
	if a.u != b.u {
		panic("cap must be equal")
	}
	// 计算 A 和 B 的差集
	// U = A - B
	// = A - (A ∩ B)]
	cp := a.Clone()
	sum := cp.summery & b.summery
	iter(sum, func(idx int) bool {
		cp.Delete(idx)
		return true
	})
	return cp
}

// ComplementBitset 求两个集合的补集，返回一个新的集合
func ComplementBitSet[T any](a, b *Bitset[T]) *Bitset[T] {
	if a.u != b.u {
		panic("cap must be equal")
	}
	// 计算 A 和 B 的补集
	// U = A + B - (A ∩ B)
	// = [A - (A ∩ B)] + [B - (A ∩ B)]
	cp := a.Clone()
	ANB := a.summery & b.summery // A ∩ B
	iter(ANB, func(idx int) bool {
		cp.Delete(idx)
		return true
	})
	sum2 := b.summery &^ ANB // B-(A ∩ B)
	iter(sum2, func(idx int) bool {
		cp.Store(idx, b.cluster[idx])
		return true
	})
	return cp
}
