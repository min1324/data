package tree

import (
	"reflect"
	"testing"
)

func checkSlice(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestAVLTree_Walk(t *testing.T) {
	avl := NewAVLTree(func(a, b any) int {
		return a.(int) - b.(int)
	})
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
	in := []int{1, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15, 17, 18, 19}
	post := []int{1, 4, 3, 6, 8, 7, 5, 11, 13, 12, 17, 19, 18, 15, 10}
	for _, v := range val {
		avl.Insert(v)
	}

	res := make([]int, 0)
	avl.PreOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, pre) {
		t.Fatalf("PreOrderWalk err,got:%v", res)
	}
	res = make([]int, 0)
	avl.InOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, in) {
		t.Fatalf("InOrderWalk err,got:%v", res)
	}

	res = make([]int, 0)
	avl.PostOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, post) {
		t.Fatalf("PostOrderWalk err,got:%v", res)
	}
}

func TestAVLTree_Find(t *testing.T) {
	avl := NewAVLTree(func(a, b any) int {
		return a.(int) - b.(int)
	})
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		avl.Insert(v)
	}
	avl.Delete(10)
	if avl.Find(10) {
		t.Fatalf("Delete 10 err")
	}
}
func TestAVLTree_Insert(t *testing.T) {
	avl := NewAVLTree(func(a, b any) int {
		return a.(int) - b.(int)
	})
	// 随机插入10000个数据，测试是否平衡
	testNum := 100
	for i := 0; i < testNum; i++ {
		avl.Insert(i)
	}
	if avl.root == nil {
		t.Fatalf("Insert err")
	}
	for i := 0; i < testNum; i++ {
		if !avl.Find(i) {
			t.Fatalf("Insert err")
		}
	}
	// 中序遍历，检查是否有序
	in := make([]int, 0)
	avl.InOrderWalk(func(v any) bool {
		in = append(in, v.(int))
		return true
	})
	for i := 0; i < len(in)-1; i++ {
		if in[i] > in[i+1] {
			t.Fatalf("InOrderWalk err")
		}
	}
}

// --- 测试用例 ---

// intComparator 整型比较器
func intComparator(a, b any) int {
	ia, _ := a.(int)
	ib, _ := b.(int)
	if ia < ib {
		return -1
	} else if ia > ib {
		return 1
	}
	return 0
}

// isBalanced 递归检查树是否平衡以及高度是否正确
func isBalanced(root *avlNode) (bool, int) {
	if root == nil {
		return true, 0
	}
	leftBalanced, leftHeight := isBalanced(root.left)
	rightBalanced, rightHeight := isBalanced(root.right)

	balanced := leftBalanced && rightBalanced
	if abs(leftHeight-rightHeight) > 1 {
		balanced = false
	}

	height := max(leftHeight, rightHeight) + 1
	if root.height != height {
		balanced = false
	}
	return balanced, height
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// checkBST 递归检查是否满足二叉搜索树性质 (中序遍历必须递增)
func checkBST(root *avlNode, minVal, maxVal int) bool {
	if root == nil {
		return true
	}
	v := root.Value.(int)
	if v <= minVal || v >= maxVal {
		return false
	}
	return checkBST(root.left, minVal, v) && checkBST(root.right, v, maxVal)
}

// TestInsertAndBalance 测试插入节点后树的平衡性和BST性质
func TestInsertAndBalance(t *testing.T) {
	avl := NewAVLTree(intComparator)

	// 顺序插入 1 到 100，如果没有平衡机制，这会退化成链表
	for i := 1; i <= 100; i++ {
		avl.Insert(i)
	}

	// 检查是否是一棵正确的BST
	if !checkBST(avl.root, -1<<31, 1<<31-1) {
		t.Error("树不满足二叉搜索树(BST)性质")
	}

	// 检查是否平衡且高度计算正确
	balanced, height := isBalanced(avl.root)
	if !balanced {
		t.Error("树不平衡或高度计算错误")
	}

	// 100个节点的AVL树，高度最大约为 1.44 * log2(100) ≈ 9.5，所以高度不应超过10
	if height > 10 {
		t.Errorf("树的高度过高: %d, 预期 <= 10", height)
	}
}

// TestFind 测试查找功能
func TestFind(t *testing.T) {
	avl := NewAVLTree(intComparator)
	values := []int{50, 30, 70, 20, 40, 60, 80, 10}
	for _, v := range values {
		avl.Insert(v)
	}

	for _, v := range values {
		if !avl.Find(v) {
			t.Errorf("未能找到应该存在的节点: %d", v)
		}
	}

	if avl.Find(999) {
		t.Error("找到了不存在的节点: 999")
	}
}

// TestDelete 测试删除节点后的平衡性和正确性
func TestDelete(t *testing.T) {
	avl := NewAVLTree(intComparator)

	// 插入 1 到 50
	for i := 1; i <= 50; i++ {
		avl.Insert(i)
	}

	// 删除所有偶数
	for i := 2; i <= 50; i += 2 {
		avl.Delete(i)
	}

	// 检查偶数是否已被删除
	for i := 2; i <= 50; i += 2 {
		if avl.Find(i) {
			t.Errorf("节点 %d 应已被删除，但仍能找到", i)
		}
	}

	// 检查奇数是否还在
	for i := 1; i <= 50; i += 2 {
		if !avl.Find(i) {
			t.Errorf("节点 %d 不应被删除，但找不到了", i)
		}
	}

	// 删除后再次检查平衡性和BST性质
	if !checkBST(avl.root, -1<<31, 1<<31-1) {
		t.Error("删除后树不满足二叉搜索树(BST)性质")
	}

	balanced, height := isBalanced(avl.root)
	if !balanced {
		t.Error("删除后树不平衡或高度计算错误")
	}

	// 剩余25个节点，高度不应超过 6
	if height > 6 {
		t.Errorf("删除后树的高度过高: %d, 预期 <= 6", height)
	}
}

// TestWalks 测试三种遍历方式
func TestWalks(t *testing.T) {
	avl := NewAVLTree(intComparator)
	// 插入之前对话中你提到的满二叉树测试用例
	pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
	for _, v := range pre {
		avl.Insert(v)
	}

	// 测试中序遍历 (应当是升序)
	var inRes []any
	avl.InOrderWalk(func(v any) bool {
		inRes = append(inRes, v.(int))
		return true
	})
	for i := 0; i < len(inRes)-1; i++ {
		if inRes[i].(int) >= inRes[i+1].(int) {
			t.Error("中序遍历结果不是升序")
		}
	}

	// 测试先序遍历
	var preRes []any
	avl.PreOrderWalk(func(v any) bool {
		preRes = append(preRes, v.(int))
		return true
	})
	if len(preRes) != len(pre) {
		t.Errorf("先序遍历长度不正确, 预期 %d, 得到 %d", len(pre), len(preRes))
	}

	// 测试后序遍历
	var postRes []any
	avl.PostOrderWalk(func(v any) bool {
		postRes = append(postRes, v.(int))
		return true
	})
	if len(postRes) != len(pre) {
		t.Errorf("后序遍历长度不正确, 预期 %d, 得到 %d", len(pre), len(postRes))
	}

	// 测试 Slice 方法
	sliceRes := avl.Slice()
	if len(sliceRes) != len(pre) {
		t.Error("Slice 方法返回长度不正确")
	}
}

// TestWalkStopCondition 测试遍历时 fn 返回 false 是否能停止
func TestWalkStopCondition(t *testing.T) {
	avl := NewAVLTree(intComparator)
	for i := 1; i <= 100; i++ {
		avl.Insert(i)
	}

	count := 0
	avl.InOrderWalk(func(v any) bool {
		count++
		return v.(int) < 10 // 遍历到 10 时停止
	})

	if count != 10 {
		t.Errorf("遍历提前停止失败，预期遍历 10 个节点，实际遍历 %d 个", count)
	}
}

// 测试失衡旋转
func TestRebalance(t *testing.T) {
	// 插入之前对话中你提到的满二叉树测试用例
	LL := []int{5, 6, 3, 2, 4, 1}
	wantLL := []int{3, 2, 1, 5, 4, 6}

	RR := []int{5, 3, 2, 4, 6, 7}
	wantRR := []int{5, 3, 2, 4, 6, 7}

	LR := []int{5, 6, 2, 1, 3, 4}
	wantLR := []int{3, 2, 1, 5, 4, 6}

	RL := []int{3, 2, 6, 5, 7, 4}
	wantRL := []int{5, 3, 2, 4, 6, 7}

	testcase := []struct {
		name   string
		Insert []int
		Want   []int
	}{
		{"LL", LL, wantLL},
		{"RR", RR, wantRR},
		{"LR", LR, wantLR},
		{"RL", RL, wantRL},
	}

	for _, tc := range testcase {
		avl := NewAVLTree(intComparator)
		for _, v := range tc.Insert {
			avl.Insert(v)
		}
		res := make([]int, 0)
		avl.PreOrderWalk(func(value any) bool {
			res = append(res, value.(int))
			return true
		})
		if !reflect.DeepEqual(res, tc.Want) {
			t.Errorf("%v 插入 %v 旋转失败，预期 %v，实际 %v", tc.name, tc.Insert, tc.Want, res)
		}
	}
}
