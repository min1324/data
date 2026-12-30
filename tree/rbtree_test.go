package tree

import (
	"fmt"
	"math/rand"
	"testing"
)

// intComparator 用于比较 int 类型的节点值
func intRBComparator(a, b any) int {
	ia := a.(int)
	ib := b.(int)
	if ia < ib {
		return -1
	} else if ia > ib {
		return 1
	}
	return 0
}

func newRBTree() *RBTree {
	var rb RBTree
	rb.Init(intRBComparator)
	return &rb
}
func colorOf(node *RBNode) RBTreeColor {
	if node == nil {
		return ColorBlack
	}
	return node.color
}

func TestRBTree_Find(t *testing.T) {
	rb := newRBTree()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		rb.Insert(v)
	}
	for _, v := range val {
		if !rb.Find(v) {
			t.Fatalf("Find %d err", v)
		}
	}
	rb.Delete(10)
	if rb.Find(10) {
		t.Fatalf("Delete 10 err")
	}
	v, ok := rb.FindMin()
	if !ok || v != 1 {
		t.Errorf("FindMin 返回错误: %v, %v", v, ok)
	}
	v, ok = rb.FindMax()
	if !ok || v != 19 {
		t.Errorf("FindMax 返回错误: %v, %v", v, ok)
	}
}

func TestRBTree_Walk(t *testing.T) {
	rb := newRBTree()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	// pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
	in := []int{1, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15, 17, 18, 19}
	// post := []int{1, 4, 3, 6, 8, 7, 5, 11, 13, 12, 17, 19, 18, 15, 10}
	for _, v := range val {
		rb.Insert(v)
	}

	res := make([]int, 0)
	rb.Walk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, in) {
		t.Fatalf("Walk err,got:%v", res)
	}
	count := 0
	rb.Walk(func(v any) bool {
		count++
		val := v.(int)
		if val > 12 {
			t.Fatalf("Walk not stop,got:%v", val)
		}
		return count < 10 // 提前终止遍历,val=12时终止
	})
	if count != 10 {
		t.Fatalf("Walk stop err,got:%v", count)
	}
}

// 确保测试能编译，如果原代码中已有 Tree 接口，此行会被忽略或覆盖
// type Tree interface {
// 	Insert(value any)
// 	Delete(val any)
// 	Find(val any) bool
// 	Walk(fn func(val any) bool)
// }

// isBalanced 检查红黑树是否满足所有平衡性质
// 返回 true 表示平衡，false 表示失衡
func isBalancedRB(t *RBTree) bool {
	root := t.root
	// 性质2：根节点是黑色（如果树为空，nilNode 也算黑色，所以直接检查颜色即可）
	if colorOf(root) != ColorBlack {
		fmt.Println("违反性质2: 根节点不是黑色")
		return false
	}

	// 使用闭包递归检查
	// 返回值：该子树的黑高（Black Height）。如果返回 -1，表示发现违反性质的情况。
	var check func(node *RBNode) int
	check = func(node *RBNode) int {
		// 空节点（nil 或 nilNode）的黑高为 0
		if isNil(node) {
			return 1 // 约定叶子节点的黑高为 1（包含自身这个黑色节点）
		}

		// 性质4：如果一个节点是红色，则它的两个子节点都是黑色
		if node.color == ColorRed {
			if colorOf(node.left) == ColorRed || colorOf(node.right) == ColorRed {
				fmt.Printf("违反性质4: 节点 %v 是红色，但其子节点也是红色\n", node.Value)
				return -1
			}
		}

		// 递归检查左右子树
		leftHeight := check(node.left)
		rightHeight := check(node.right)

		if leftHeight == -1 || rightHeight == -1 {
			return -1
		}

		// 性质5：从任一节点到其每个叶子节点的所有简单路径都包含相同数目的黑色节点
		if leftHeight != rightHeight {
			fmt.Printf("违反性质5: 节点 %v 的左右子树黑高不一致 (左:%d, 右:%d)\n", node.Value, leftHeight, rightHeight)
			return -1
		}

		// 计算当前节点的黑高
		blackHeight := leftHeight
		if node.color == ColorBlack {
			blackHeight++
		}
		return blackHeight
	}

	// 性质3：每个叶子节点（NIL节点）是黑色。 -> 由 colorOf 保证。

	// 检查 BST 性质：中序遍历是否严格递增
	var prev *RBNode = nil
	bstValid := true
	t.Walk(func(val any) bool {
		if prev != nil {
			if intRBComparator(prev.Value, val) >= 0 {
				fmt.Printf("违反BST性质: %v 出现在 %v 之后\n", prev.Value, val)
				bstValid = false
				return false // 终止遍历
			}
		}
		prev = &RBNode{Value: val} // 记录前一个节点
		return true
	})

	if !bstValid {
		return false
	}

	// 执行红黑树性质检查
	return check(root) != -1
}

// TestInsert 测试插入操作后树是否保持平衡
func TestInsert(t *testing.T) {
	tree := newRBTree()

	// 插入一些随机数
	values := make([]int, 100)
	for i := 0; i < 100; i++ {
		v := rand.Intn(1000)
		values[i] = v
		tree.Insert(v)
		if !isBalancedRB(tree) {
			t.Fatalf("插入 %d 后树失去平衡", v)
		}
	}

	// 确保所有插入的值都能找到
	for _, v := range values {
		if !tree.Find(v) {
			t.Fatalf("插入的值 %d 未找到", v)
		}
	}
}

// TestDelete 测试删除操作后树是否保持平衡
func TestDeleteRB(t *testing.T) {
	tree := newRBTree()

	// 1. 插入 1 到 100
	for i := 1; i <= 100; i++ {
		tree.Insert(i)
	}

	if !isBalancedRB(tree) {
		t.Fatal("插入后树失去平衡")
	}

	values := make([]int, 100)
	// 2. 随机打乱并依次删除
	rand.Shuffle(100, func(i, j int) {
		values[i], values[j] = values[j], values[i]
	})

	// 复制一份用于测试
	toDelete := make([]int, 100)
	for i := 1; i <= 100; i++ {
		toDelete[i-1] = i
	}
	rand.Shuffle(len(toDelete), func(i, j int) {
		toDelete[i], toDelete[j] = toDelete[j], toDelete[i]
	})

	// 3. 逐个删除并验证
	for _, v := range toDelete {
		tree.Delete(v)
		if !isBalancedRB(tree) {
			t.Fatalf("删除 %d 后树失去平衡", v)
		}
		if tree.Find(v) {
			t.Fatalf("删除的值 %d 仍然存在", v)
		}
	}

	// 4. 确保树已空
	if _, ok := tree.FindMin(); ok {
		t.Fatal("树应该为空，但 FindMin 返回了结果")
	}
	if val, ok := tree.FindMax(); ok {
		t.Fatalf("树应该为空，但 FindMax 返回了 %v", val)
	}
}

// TestEdgeCases 测试边界情况
func TestEdgeCases(t *testing.T) {
	tree := newRBTree()
	// 删除不存在的值不应 panic
	tree.Delete(999)

	// 插入重复值
	tree.Insert(10)
	tree.Insert(10)
	tree.Insert(10)
	if !isBalancedRB(tree) {
		t.Fatal("插入重复值后树失去平衡")
	}

	// 删除重复值
	tree.Delete(10)
	tree.Delete(10)
	if !isBalancedRB(tree) {
		t.Fatal("删除重复值后树失去平衡")
	}
}
