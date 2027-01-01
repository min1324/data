package set

import (
	"fmt"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

// 辅助函数：快速创建并填充一棵树
func setupTree(size int, data []int) *VEBTree {
	t := NewVEBTree(size)
	for _, v := range data {
		t.Insert(v)
	}
	return t
}

// 辅助函数：将树中的元素提取为一个切片 (通过不断找后继)
func treeToSlice(t *VEBTree) []int {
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

// --- 1. 基础功能测试 ---

func TestBasicInsertAndContains(t *testing.T) {
	// 测试奇数幂 U=8
	veb := NewVEBTree(8)
	data := []int{0, 3, 7}
	for _, v := range data {
		veb.Insert(v)
	}

	for _, v := range data {
		if !veb.Contains(v) {
			t.Errorf("Contains(%d) = false; want true", v)
		}
	}

	if veb.Contains(1) {
		t.Errorf("Contains(1) = true; want false")
	}
	if veb.Contains(5) {
		t.Errorf("Contains(5) = true; want false")
	}
}

func TestDelete(t *testing.T) {
	veb := NewVEBTree(16)
	data := []int{1, 2, 5, 7, 10, 15}
	for _, v := range data {
		veb.Insert(v)
	}

	// 删除中间元素
	veb.Delete(5)
	if veb.Contains(5) {
		t.Errorf("After Delete(5), Contains(5) = true; want false")
	}
	if veb.min != 1 || veb.max != 15 {
		t.Errorf("After Delete(5), min=%d, max=%d; want min=1, max=15", veb.min, veb.max)
	}

	// 删除最小值
	veb.Delete(1)
	if veb.Contains(1) {
		t.Errorf("After Delete(1), Contains(1) = true; want false")
	}
	if veb.min != 2 {
		t.Errorf("After Delete(1), min=%d; want 2", veb.min)
	}

	// 删除最大值
	veb.Delete(15)
	if veb.Contains(15) {
		t.Errorf("After Delete(15), Contains(15) = true; want false")
	}
	if veb.max != 10 {
		t.Errorf("After Delete(15), max=%d; want 10", veb.max)
	}
}

// --- 2. 前驱与后继测试 ---

func TestPredecessorAndSuccessor(t *testing.T) {
	veb := NewVEBTree(64)
	data := []int{5, 10, 100, 1000} // 注意 U=64 时，100 和 1000 越界，这里改用合理数据
	data = []int{5, 12, 25, 40, 60}
	for _, v := range data {
		veb.Insert(v)
	}

	// 测试后继
	if veb.Successor(12) != 25 {
		t.Errorf("Successor(12) = %d; want 25", veb.Successor(12))
	}
	if veb.Successor(40) != 60 {
		t.Errorf("Successor(40) = %d; want 60", veb.Successor(40))
	}
	if veb.Successor(60) != -1 {
		t.Errorf("Successor(60) = %d; want -1", veb.Successor(60))
	}

	// 测试前驱
	if veb.Predecessor(12) != 5 {
		t.Errorf("Predecessor(12) = %d; want 5", veb.Predecessor(12))
	}
	if veb.Predecessor(40) != 25 {
		t.Errorf("Predecessor(40) = %d; want 25", veb.Predecessor(40))
	}
	if veb.Predecessor(5) != -1 {
		t.Errorf("Predecessor(5) = %d; want -1", veb.Predecessor(5))
	}

	// 测试边界快速路径
	if veb.Successor(0) != 5 {
		t.Errorf("Successor(0) = %d; want 5", veb.Successor(0))
	}
	if veb.Predecessor(63) != 60 {
		t.Errorf("Predecessor(63) = %d; want 60", veb.Predecessor(63))
	}
}

// --- 3. 集合运算测试 ---

func TestSetOperations(t *testing.T) {
	// 设定全域大小为 16
	treeA := setupTree(16, []int{1, 2, 5, 7, 10, 15})
	treeB := setupTree(16, []int{2, 5, 8, 10, 12})

	// --- 1. 并集测试 ---
	// A ∪ B = {1, 2, 5, 7, 8, 10, 12, 15}
	unionTree := Union(treeA, treeB)
	expectedUnion := []int{1, 2, 5, 7, 8, 10, 12, 15}
	if !reflect.DeepEqual(treeToSlice(unionTree), expectedUnion) {
		t.Errorf("Union failed.\nGot:  %v\nWant: %v", treeToSlice(unionTree), expectedUnion)
	} else {
		fmt.Println("✅ Union passed:", treeToSlice(unionTree))
	}

	// --- 2. 差集测试 ---
	// A - B = {1, 7, 15}
	subTree := Subtract(treeA, treeB)
	expectedSub := []int{1, 7, 15}
	if !reflect.DeepEqual(treeToSlice(subTree), expectedSub) {
		t.Errorf("Subtract failed.\nGot:  %v\nWant: %v", treeToSlice(subTree), expectedSub)
	} else {
		fmt.Println("✅ Subtract passed:", treeToSlice(subTree))
	}

	// --- 3. 交集测试 ---
	// A ∩ B = {2, 5, 10}
	interTree := Intersect(treeA, treeB)
	expectedInter := []int{2, 5, 10}
	if !reflect.DeepEqual(treeToSlice(interTree), expectedInter) {
		t.Errorf("Intersect failed.\nGot:  %v\nWant: %v", treeToSlice(interTree), expectedInter)
	} else {
		fmt.Println("✅ Intersect passed:", treeToSlice(interTree))
	}

	// --- 4. 补集测试 ---
	// ~A (全域 0-15) = {0, 3, 4, 6, 8, 9, 11, 12, 13, 14}
	compTree := Complement(treeA)
	expectedComp := []int{0, 3, 4, 6, 8, 9, 11, 12, 13, 14}
	if !reflect.DeepEqual(treeToSlice(compTree), expectedComp) {
		t.Errorf("Complement failed.\nGot:  %v\nWant: %v", treeToSlice(compTree), expectedComp)
	} else {
		fmt.Println("✅ Complement passed:", treeToSlice(compTree))
	}

	// --- 5. 验证原树未被修改 ---
	// 纯函数不应修改原对象，A 应该保持不变
	if !reflect.DeepEqual(treeToSlice(treeA), []int{1, 2, 5, 7, 10, 15}) {
		t.Errorf("Original tree A was modified!\nGot:  %v\nWant: %v", treeToSlice(treeA), []int{1, 2, 5, 7, 10, 15})
	} else {
		fmt.Println("✅ Original tree A unmodified:", treeToSlice(treeA))
	}
	t.Fail()
}

// --- 4. 性能基准测试 ---

func BenchmarkVEBTree(b *testing.B) {
	// 创建一个 24位整数的树 (U = 16,777,216)
	veb := NewVEBTree(1 << 24)
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// 预填充 100 万个随机数据
	for i := 0; i < 1000000; i++ {
		veb.Insert(r.Intn(1 << 24))
	}

	b.ResetTimer()

	// 测试混合操作的性能
	for i := 0; i < b.N; i++ {
		x := r.Intn(1 << 24)
		veb.Insert(x)
		veb.Successor(x)
		veb.Predecessor(x)
		veb.Delete(x)
	}
}
