package tree

import (
	"fmt"
	"math/rand"
	"testing"
)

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

func newAvl() *AVLTree {
	var avl AVLTree
	avl.Init(intComparator)
	return &avl
}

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
	avl := newAvl()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	// pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
	in := []int{1, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15, 17, 18, 19}
	// post := []int{1, 4, 3, 6, 8, 7, 5, 11, 13, 12, 17, 19, 18, 15, 10}
	for _, v := range val {
		avl.Insert(v)
	}

	res := make([]int, 0)
	avl.Walk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, in) {
		t.Fatalf("Walk err,got:%v", res)
	}
	count := 0
	avl.Walk(func(v any) bool {
		count++
		val := v.(int)
		if val > 12 {
			t.Fatalf("Walk not stop,got:%v", val)
		}
		return count < 10 // 提前终止遍历,val>12时终止
	})
	if count != 10 {
		t.Fatalf("Walk stop err,got:%v", count)
	}
	// avl.PreOrderWalk(func(v any) bool {
	// 	res = append(res, v.(int))
	// 	return true
	// })
	// if !checkSlice(res, pre) {
	// 	t.Fatalf("PreOrderWalk err,got:%v", res)
	// }
	// res = make([]int, 0)
	// avl.InOrderWalk(func(v any) bool {
	// 	res = append(res, v.(int))
	// 	return true
	// })
	// if !checkSlice(res, in) {
	// 	t.Fatalf("InOrderWalk err,got:%v", res)
	// }

	// res = make([]int, 0)
	// avl.PostOrderWalk(func(v any) bool {
	// 	res = append(res, v.(int))
	// 	return true
	// })
	// if !checkSlice(res, post) {
	// 	t.Fatalf("PostOrderWalk err,got:%v", res)
	// }
}

func TestAVLTree_Insert(t *testing.T) {
	avl := newAvl()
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
	avl.Walk(func(v any) bool {
		in = append(in, v.(int))
		return true
	})
	for i := 0; i < len(in)-1; i++ {
		if in[i] > in[i+1] {
			t.Fatalf("InOrderWalk err")
		}
	}
}

// TestFind 测试查找功能
func TestFind(t *testing.T) {
	avl := newAvl()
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

	v, ok := avl.FindMin()
	if !ok || v != 10 {
		t.Errorf("FindMin 返回错误: %v, %v", v, ok)
	}
	v, ok = avl.FindMax()
	if !ok || v != 80 {
		t.Errorf("FindMax 返回错误: %v, %v", v, ok)
	}
}

// checkAVLBalance 递归检查 AVL 树是否满足平衡条件（左右子树高度差 <= 1）
// 同时验证节点的 height 属性是否正确维护
// 返回值：当前节点的高度。如果返回 -1，表示发现不平衡或 height 错误。
func checkAVLBalance(root *avlNode) int {
	if root == nil {
		return 0
	}

	leftHeight := checkAVLBalance(root.left)
	if leftHeight == -1 {
		return -1
	}

	rightHeight := checkAVLBalance(root.right)
	if rightHeight == -1 {
		return -1
	}

	// 检查平衡条件：左右子树高度差不能超过 1
	diff := leftHeight - rightHeight
	if diff > 1 || diff < -1 {
		fmt.Printf("违反AVL性质: 节点 %v 的左右子树高度差为 %d (左:%d, 右:%d)\n", root.Value, diff, leftHeight, rightHeight)
		return -1
	}

	// 检查 height 属性是否与实际计算的高度一致
	expectedHeight := max(leftHeight, rightHeight) + 1
	if root.height != expectedHeight {
		fmt.Printf("Height错误: 节点 %v 的 height 属性为 %d，但实际应为 %d\n", root.Value, root.height, expectedHeight)
		return -1
	}

	return expectedHeight
}

// isBalanced 检查整棵树是否平衡且有序
func isBalanced(t *AVLTree) bool {
	// 1. 检查平衡性和高度
	if checkAVLBalance(t.root) == -1 {
		return false
	}

	// 2. 检查二叉搜索树（BST）性质：中序遍历是否严格递增
	var prev *int = nil
	bstValid := true
	t.Walk(func(val any) bool {
		v := val.(int)
		if prev != nil && *prev >= v {
			fmt.Printf("违反BST性质: %d 出现在 %d 之后\n", *prev, v)
			bstValid = false
			return false // 终止遍历
		}
		prev = &v
		return true
	})

	return bstValid
}

// TestInsert 测试插入操作后树是否保持平衡
func TestInsertAVL(t *testing.T) {
	tree := newAvl()

	// 使用 map 生成不重复的随机数
	uniqueVals := make(map[int]bool)
	for len(uniqueVals) < 1000 {
		v := rand.Intn(10000)
		uniqueVals[v] = true
	}

	for v := range uniqueVals {
		tree.Insert(v)
		if !isBalanced(tree) {
			t.Fatalf("插入 %d 后树失去平衡", v)
		}
	}

	// 确保所有插入的值都能找到
	for v := range uniqueVals {
		if !tree.Find(v) {
			t.Fatalf("插入的值 %d 未找到", v)
		}
	}
}

// TestDelete 测试删除操作后树是否保持平衡
func TestDeleteAVL(t *testing.T) {
	tree := newAvl()

	// 1. 插入 1 到 1000
	values := make([]int, 1000)
	for i := 1; i <= 1000; i++ {
		tree.Insert(i)
		values[i-1] = i
	}

	if !isBalanced(tree) {
		t.Fatal("插入后树失去平衡")
	}

	// 2. 随机打乱删除顺序
	rand.Shuffle(len(values), func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})

	// 3. 逐个删除并验证
	for _, v := range values {
		tree.Delete(v)
		if !isBalanced(tree) {
			t.Fatalf("删除 %d 后树失去平衡", v)
		}
		if tree.Find(v) {
			t.Fatalf("删除的值 %d 仍然存在", v)
		}
	}

	// 4. 确保树已空
	if val, ok := tree.FindMin(); ok {
		t.Fatalf("树应该为空，但 FindMin 返回了 %v", val)
	}
	if val, ok := tree.FindMax(); ok {
		t.Fatalf("树应该为空，但 FindMax 返回了 %v", val)
	}
}

// TestEdgeCases 测试边界情况
func TestEdgeCasesAVL(t *testing.T) {
	tree := newAvl()

	// 删除不存在的值不应 panic
	tree.Delete(999)

	// 插入重复值应被忽略
	tree.Insert(10)
	tree.Insert(10)
	tree.Insert(10)

	if !isBalanced(tree) {
		t.Fatal("插入重复值后树失去平衡")
	}

	// 树中应只有一个 10
	count := 0
	tree.Walk(func(val any) bool {
		if val.(int) == 10 {
			count++
		}
		return true
	})
	if count != 1 {
		t.Fatalf("树中存在 %d 个 10，期望为 1", count)
	}

	// 测试中序遍历的有序性
	tree.Insert(5)
	tree.Insert(15)
	tree.Insert(3)
	tree.Insert(7)

	slice := tree.Slice()
	expected := []any{3, 5, 7, 10, 15}
	if len(slice) != len(expected) {
		t.Fatalf("Slice 长度不匹配，期望 %d，实际 %d", len(expected), len(slice))
	}
	for i, v := range slice {
		if v.(int) != expected[i].(int) {
			t.Fatalf("Slice 第 %d 个元素不匹配，期望 %d，实际 %d", i, expected[i], v)
		}
	}
}

// // --- 测试用例 ---

// // isBalanced 递归检查树是否平衡以及高度是否正确
// func isBalanced(root *avlNode) (bool, int) {
// 	if root == nil {
// 		return true, 0
// 	}
// 	leftBalanced, leftHeight := isBalanced(root.left)
// 	rightBalanced, rightHeight := isBalanced(root.right)

// 	balanced := leftBalanced && rightBalanced
// 	if abs(leftHeight-rightHeight) > 1 {
// 		balanced = false
// 	}

// 	height := max(leftHeight, rightHeight) + 1
// 	if root.height != height {
// 		balanced = false
// 	}
// 	return balanced, height
// }

// func abs(x int) int {
// 	if x < 0 {
// 		return -x
// 	}
// 	return x
// }

// // checkBST 递归检查是否满足二叉搜索树性质 (中序遍历必须递增)
// func checkBST(root *avlNode, minVal, maxVal int) bool {
// 	if root == nil {
// 		return true
// 	}
// 	v := root.Value.(int)
// 	if v <= minVal || v >= maxVal {
// 		return false
// 	}
// 	return checkBST(root.left, minVal, v) && checkBST(root.right, v, maxVal)
// }

// // TestInsertAndBalance 测试插入节点后树的平衡性和BST性质
// func TestInsertAndBalance(t *testing.T) {
// 	avl := newAvl()

// 	// 顺序插入 1 到 100，如果没有平衡机制，这会退化成链表
// 	for i := 1; i <= 1000; i++ {
// 		avl.Insert(i)
// 	}

// 	// 检查是否是一棵正确的BST
// 	if !checkBST(avl.root, -1<<31, 1<<31-1) {
// 		t.Error("树不满足二叉搜索树(BST)性质")
// 	}

// 	// 检查是否平衡且高度计算正确
// 	balanced, height := isBalanced(avl.root)
// 	if !balanced {
// 		t.Error("树不平衡或高度计算错误")
// 	}

// 	// 100个节点的AVL树，高度最大约为 1.44 * log2(100) ≈ 9.5，所以高度不应超过10
// 	if height > 10 {
// 		t.Errorf("树的高度过高: %d, 预期 <= 10", height)
// 	}
// }

// // TestDelete 测试删除节点后的平衡性和正确性
// func TestDelete(t *testing.T) {
// 	avl := newAvl()

// 	// 插入 1 到 50
// 	for i := 1; i <= 50; i++ {
// 		avl.Insert(i)
// 	}

// 	// 删除所有偶数
// 	for i := 2; i <= 50; i += 2 {
// 		avl.Delete(i)
// 	}

// 	// 检查偶数是否已被删除
// 	for i := 2; i <= 50; i += 2 {
// 		if avl.Find(i) {
// 			t.Errorf("节点 %d 应已被删除，但仍能找到", i)
// 		}
// 	}

// 	// 检查奇数是否还在
// 	for i := 1; i <= 50; i += 2 {
// 		if !avl.Find(i) {
// 			t.Errorf("节点 %d 不应被删除，但找不到了", i)
// 		}
// 	}

// 	// 删除后再次检查平衡性和BST性质
// 	if !checkBST(avl.root, -1<<31, 1<<31-1) {
// 		t.Error("删除后树不满足二叉搜索树(BST)性质")
// 	}

// 	balanced, height := isBalanced(avl.root)
// 	if !balanced {
// 		t.Error("删除后树不平衡或高度计算错误")
// 	}

// 	// 剩余25个节点，高度不应超过 6
// 	if height > 6 {
// 		t.Errorf("删除后树的高度过高: %d, 预期 <= 6", height)
// 	}
// }

// // TestWalks 测试三种遍历方式
// func TestWalks(t *testing.T) {
// 	avl := newAvl()
// 	// 插入之前对话中你提到的满二叉树测试用例
// 	pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
// 	for _, v := range pre {
// 		avl.Insert(v)
// 	}

// 	// 测试中序遍历 (应当是升序)
// 	var inRes []any
// 	avl.InOrderWalk(func(v any) bool {
// 		inRes = append(inRes, v.(int))
// 		return true
// 	})
// 	for i := 0; i < len(inRes)-1; i++ {
// 		if inRes[i].(int) >= inRes[i+1].(int) {
// 			t.Error("中序遍历结果不是升序")
// 		}
// 	}

// 	// 测试先序遍历
// 	var preRes []any
// 	avl.PreOrderWalk(func(v any) bool {
// 		preRes = append(preRes, v.(int))
// 		return true
// 	})
// 	if len(preRes) != len(pre) {
// 		t.Errorf("先序遍历长度不正确, 预期 %d, 得到 %d", len(pre), len(preRes))
// 	}

// 	// 测试后序遍历
// 	var postRes []any
// 	avl.PostOrderWalk(func(v any) bool {
// 		postRes = append(postRes, v.(int))
// 		return true
// 	})
// 	if len(postRes) != len(pre) {
// 		t.Errorf("后序遍历长度不正确, 预期 %d, 得到 %d", len(pre), len(postRes))
// 	}

// 	// 测试 Slice 方法
// 	sliceRes := avl.Slice()
// 	if len(sliceRes) != len(pre) {
// 		t.Error("Slice 方法返回长度不正确")
// 	}
// }

// // 测试失衡旋转
// func TestRebalance(t *testing.T) {
// 	// 插入之前对话中你提到的满二叉树测试用例
// 	LL := []int{5, 6, 3, 2, 4, 1}
// 	wantLL := []int{3, 2, 1, 5, 4, 6}

// 	RR := []int{5, 3, 2, 4, 6, 7}
// 	wantRR := []int{5, 3, 2, 4, 6, 7}

// 	LR := []int{5, 6, 2, 1, 3, 4}
// 	wantLR := []int{3, 2, 1, 5, 4, 6}

// 	RL := []int{3, 2, 6, 5, 7, 4}
// 	wantRL := []int{5, 3, 2, 4, 6, 7}

// 	testcase := []struct {
// 		name   string
// 		Insert []int
// 		Want   []int
// 	}{
// 		{"LL", LL, wantLL},
// 		{"RR", RR, wantRR},
// 		{"LR", LR, wantLR},
// 		{"RL", RL, wantRL},
// 	}

// 	for _, tc := range testcase {
// 		avl := newAvl()
// 		for _, v := range tc.Insert {
// 			avl.Insert(v)
// 		}
// 		res := make([]int, 0)
// 		avl.PreOrderWalk(func(value any) bool {
// 			res = append(res, value.(int))
// 			return true
// 		})
// 		if !reflect.DeepEqual(res, tc.Want) {
// 			t.Errorf("%v 插入 %v 旋转失败，预期 %v，实际 %v", tc.name, tc.Insert, tc.Want, res)
// 		}
// 	}
// }
