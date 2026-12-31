package tree

import (
	"testing"
)

func intBstComparator(a, b any) int {
	ia, _ := a.(int)
	ib, _ := b.(int)
	if ia < ib {
		return -1
	} else if ia > ib {
		return 1
	}
	return 0
}

func newBst() *BSTree {
	var bst BSTree
	bst.Init(intBstComparator)
	return &bst
}

func TestBSTree_Insert(t *testing.T) {
	bst := newBst()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		bst.Insert(v)
	}

	got := bst.Slice()
	t.Logf("walk:%v", got)
	if len(got) != len(val) {
		t.Errorf("expected %v, got %v", val, got)
	}
	m, ok := bst.FindMin()
	if m != 1 || !ok {
		t.Errorf("expected 1, got %v", m)
	}

	// 删除叶子节点
	bst.Delete(7)
	if bst.Find(7) {
		t.Errorf("删除7后: expected false, got %v", bst.Find(7))
	}
	got = bst.Slice()
	t.Logf("删除7后:%v", got)
	if len(got) != len(val)-1 {
		t.Errorf("expected %v, got %v", val, got)
	}
	bst.Delete(10)
	if bst.Find(10) {
		t.Errorf("删除10后: expected false, got %v", bst.Find(10))
	}
	got = bst.Slice()
	t.Logf("删除10后:%v", got)
	m, ok = bst.FindMax()
	if m != 19 || !ok {
		t.Errorf("FindMax expected 19, got %v", m)
	}
	bst.Delete(m)
	m, ok = bst.FindMax()
	if m == 19 {
		t.Errorf("删除最大值19 , got %v", m)
	}
	got = bst.Slice()
	t.Logf("删除最大值19后:%v", got)
	res := make([]int, 0)
	bst.Walk(func(val any) bool {
		if val.(int) == 13 {
			return false
		}
		res = append(res, val.(int))
		return true
	})
	t.Logf("walk stop at 13:%v", res)

}

// TestFind 测试查找功能
func TestBSFind(t *testing.T) {
	avl := newBst()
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

func TestBSTree_Delete(t *testing.T) {
	bst := newBst()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		bst.Insert(v)
	}

	bst.Delete(7)
	bst.Delete(8)
	bst.Delete(12)
	bst.Delete(11)
	bst.Delete(10)
	if bst.Find(7) || bst.Find(8) || bst.Find(12) || bst.Find(11) || bst.Find(10) {
		t.Errorf("删除7,8,12,11,10后: expected false, got %v", bst.Find(7))
	}
	for _, v := range val {
		bst.Delete(v)
	}
	if bst.Find(10) {
		t.Errorf("删除所有节点后: expected false, got %v", bst.Find(10))
	}
	v, ok := bst.FindMin()
	if ok {
		t.Errorf("FindMin expected 0, got %v,%v", v, ok)
	}
	v, ok = bst.FindMax()
	if ok {
		t.Errorf("FindMax expected 0, got %v,%v", v, ok)
	}
}

func TestBSTree_Walk(t *testing.T) {
	bst := newBst()
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		bst.Insert(v)
	}
	want := []int{1, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15, 17, 18, 19}
	got := bst.Slice()
	if len(got) != len(want) {
		t.Errorf("expected len %v, got %v", len(want), len(got))
	}
	for i, v := range want {
		if v != got[i] {
			t.Errorf("expected %v, got %v", v, got[i])
		}
	}
}

// TestWalks 测试三种遍历方式
func TestWalks(t *testing.T) {
	avl := newBst()
	// 插入之前对话中你提到的满二叉树测试用例
	val := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	pre := []int{10, 5, 3, 1, 4, 7, 6, 8, 15, 12, 11, 13, 18, 17, 19}
	in := []int{1, 3, 4, 5, 6, 7, 8, 10, 11, 12, 13, 15, 17, 18, 19}
	post := []int{1, 4, 3, 6, 8, 7, 5, 11, 13, 12, 17, 19, 18, 15, 10}
	lev := []int{10, 5, 15, 3, 7, 12, 18, 1, 4, 6, 8, 11, 13, 17, 19}
	for _, v := range val {
		avl.Insert(v)
	}

	// 测试先序遍历
	res := make([]int, 0)
	avl.PreOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, pre) {
		t.Fatalf("PreOrderWalk err,\ngot: %v\nwant:%v", res, pre)
	}
	// 测试中序遍历
	res = make([]int, 0)
	avl.InOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, in) {
		t.Fatalf("InOrderWalk err,\ngot: %v\nwant:%v", res, in)
	}

	// 测试后序遍历
	res = make([]int, 0)
	avl.PostOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, post) {
		t.Fatalf("PostOrderWalk err,\ngot: %v\nwant:%v", res, post)
	}
	// 测试层序遍历
	res = make([]int, 0)
	avl.LevelOrderWalk(func(v any) bool {
		res = append(res, v.(int))
		return true
	})
	if !checkSlice(res, lev) {
		t.Fatalf("LevelOrderWalk err,\ngot: %v\nwant:%v", res, lev)
	}
}
