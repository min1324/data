package tree

import (
	"math/rand"

	"github.com/min1324/data/queue"
)

// 比较函数相当于(a-b),返回值: -1: a < b, 0: a == b, 1: a > b
type CmpFn func(a, b any) int

// CMP 返回值: Small: a < b, Equal: a == b, Large: a > b
const (
	Small = iota - 1
	Equal
	Large
)

// 二叉查找树(非递归实现)
type BSTree struct {
	cmpFn CmpFn
	root  *bsNode
}

type bsNode struct {
	// parent *bsNode
	left  *bsNode
	right *bsNode
	Value any
}

func NewBSTree(fn func(a, b any) int) Tree {
	b := &BSTree{cmpFn: fn}
	return b
}

// Init 初始化二叉查找树
func (bst *BSTree) Init(fn func(a, b any) int) {
	bst.cmpFn = fn
}

// find 查找节点val，如果val不存在，则返回nil
func (bst *BSTree) Find(val any) bool {
	return bst.find(val) != nil
}

func (bst *BSTree) find(val any) *bsNode {
	_, n, _ := bst.findFunc(bst.root, func(e *bsNode) int {
		return bst.cmpFn(val, e.Value)
	})
	return n
}

// findFunc 查找树中 cmp(val, node.Value) == 0 的节点 node.
// 如果找不到，则返回 parent, nil, false, parent 为最后一次比较的节点。
// 如果找到，则返回 parent, node, true, 如果 parent 为 nil，则表示 node 是根节点
// 如果 root 为空，则返回 nil, nil, false
func (bst *BSTree) findFunc(root *bsNode, cmpFn func(node *bsNode) int) (p, n *bsNode, found bool) {
	x := root
	var y *bsNode
	for x != nil {
		res := cmpFn(x)
		if res == 0 {
			// x 是找到的节点，y 是 x 的父节点,
			// x 不为空, y 为空则 x 是根节点
			return y, x, true
		}
		y = x
		if res < 0 {
			x = x.left
		} else {
			// cmp > 0
			x = x.right
		}
	}
	// y 是最后一次比较的节点
	return y, nil, false
}

// FindMin 查找树中最小值节点
func (bst *BSTree) FindMin() (val any, ok bool) {
	_, minval, _ := bst.findMin(bst.root)
	if minval == nil {
		return nil, false
	}
	return minval.Value, true
}

// 搜索树 root 中最小值节点,root不能为空
func (bst *BSTree) findMin(root *bsNode) (p, n *bsNode, found bool) {
	return bst.findFunc(root, func(e *bsNode) int {
		if e.left == nil {
			return Equal
		}
		return Small
	})
}

// FindMax 查找树中最大值节点
func (bst *BSTree) FindMax() (val any, ok bool) {
	_, maxval, _ := bst.findMax(bst.root)
	if maxval == nil {
		return nil, false
	}
	return maxval.Value, true
}

// 搜索树 root 中最大值节点,root不能为空
func (bst *BSTree) findMax(root *bsNode) (p, n *bsNode, found bool) {
	return bst.findFunc(root, func(e *bsNode) int {
		if e.right == nil {
			return Equal
		}
		return Large
	})
}

// Insert 插入节点val，如果val已经存在，则忽略
func (bst *BSTree) Insert(val any) {
	e := &bsNode{Value: val}
	bst.insert(bst.root, e)
}

// insert 把节点n插入到 root 树中，返回插入的节点
func (bst *BSTree) insert(root *bsNode, n *bsNode) *bsNode {
	p, _, found := bst.findFunc(root, func(e *bsNode) int {
		return bst.cmpFn(n.Value, e.Value)
	})
	// 如果找到，则忽略
	if found {
		return n
	}
	// 找不到，把节点插入到 p 的子节点
	// TODO:  n.parent = p  // 修复： n 的父节点
	if p == nil {
		bst.root = n
	} else if bst.cmpFn(n.Value, p.Value) < Equal {
		p.left = n
	} else {
		p.right = n
	}
	return n
}

// Delete 删除节点val，如果val不存在，则忽略
func (bst *BSTree) Delete(val any) {
	p, n, _ := bst.findFunc(bst.root, func(node *bsNode) int {
		return bst.cmpFn(val, node.Value)
	})
	if n == nil {
		return
	}
	bst.delete(p, n)
}

// 删除节点 n, parent 是 n 的父节点
func (bst *BSTree) delete(parent, n *bsNode) {
	// 1. n 没有孩子
	if n.left == nil && n.right == nil {
		if parent == nil {
			// n 为根节点
			bst.root = nil
		} else if parent.left == n {
			parent.left = nil
		} else {
			parent.right = nil
		}
		return
	}
	// 2. n 有 2 个孩子
	if n.left != nil && n.right != nil {
		// 随机选择删除左孩子中最大值节点或右孩子中最小值节点
		if rand.Intn(2) == 0 {
			p, min, _ := bst.findMin(n.right)
			n.Value = min.Value
			bst.delete(p, min)
		} else {
			p, max, _ := bst.findMax(n.left)
			n.Value = max.Value
			bst.delete(p, max)
		}
		return
	}
	// 3. n 只有一个孩子的节点
	var child *bsNode
	if n.left != nil {
		child = n.left
	} else {
		child = n.right
	}
	// TODO: children.parent = parent  // 修复： n 的父节点
	if parent == nil {
		bst.root = child
	} else if parent.left == n {
		parent.left = child
	} else {
		parent.right = child
	}

}

// Walk 中序遍历二叉查找树，如果f返回false，则停止遍历
func (bst *BSTree) Walk(fn func(val any) bool) {
	bst.walk(bst.root, fn)
}

func (bst *BSTree) walk(root *bsNode, fn func(val any) bool) bool {
	if root == nil {
		return true
	}
	if !bst.walk(root.left, fn) {
		return false
	}
	if !fn(root.Value) {
		return false
	}
	if !bst.walk(root.right, fn) {
		return false
	}
	return true
}

func (bst *BSTree) Slice() []any {
	var s []any
	bst.Walk(func(val any) bool {
		s = append(s, val)
		return true
	})
	return s
}

// 先序遍历
func (bst *BSTree) PreOrderWalk(fn func(val any) bool) {
	bst.preOrder(bst.root, fn)
}

func (bst *BSTree) preOrder(root *bsNode, fn func(val any) bool) bool {
	// 递归实现
	if root == nil {
		return true
	}
	if !fn(root.Value) {
		return false
	}
	if !bst.preOrder(root.left, fn) {
		return false
	}
	if !bst.preOrder(root.right, fn) {
		return false
	}
	return true
}

// 中序遍历
func (bst *BSTree) InOrderWalk(fn func(val any) bool) {
	bst.inOrder(bst.root, fn)
}

func (bst *BSTree) inOrder(root *bsNode, fn func(val any) bool) bool {
	// 递归实现
	if root == nil {
		return true
	}
	if !bst.inOrder(root.left, fn) {
		return false
	}
	if !fn(root.Value) {
		return false
	}
	if !bst.inOrder(root.right, fn) {
		return false
	}
	return true
}

// 后序遍历
func (bst *BSTree) PostOrderWalk(fn func(val any) bool) {
	bst.postOrder(bst.root, fn)
}

// 先输出左后右，最后根节点
func (bst *BSTree) postOrder(root *bsNode, fn func(val any) bool) bool {
	// 递归实现
	if root == nil {
		return true
	}
	if !bst.postOrder(root.left, fn) {
		return false
	}
	if !bst.postOrder(root.right, fn) {
		return false
	}
	if !fn(root.Value) {
		return false
	}
	return true
}

// 层序遍历, 从上到下，从左到右
func (bst *BSTree) LevelOrderWalk(fn func(val any) bool) {
	bst.levelOrder(bst.root, fn)
}

func (bst *BSTree) levelOrder(root *bsNode, fn func(val any) bool) {
	if root == nil {
		return
	}
	q := queue.NewUnboundType[*bsNode]()
	q.Push(root)
	for !q.Empty() {
		e, ok := q.Pop()
		if !ok {
			break
		}
		if !fn(e.Value) {
			return
		}
		if e.left != nil {
			q.Push(e.left)
		}
		if e.right != nil {
			q.Push(e.right)
		}
	}
}
