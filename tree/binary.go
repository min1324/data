package tree

import (
	"math/rand"
)

const (
	Small = iota - 1
	Equal
	Large
)

// 二叉查找树(非递归实现)
type BinarySearchTree struct {
	cmp  func(a, b any) int // 比较函数相当于(a-b),返回值: -1: a < b, 0: a == b, 1: a > b
	root *binaryNode
}

type binaryNode struct {
	parent *binaryNode
	left   *binaryNode
	right  *binaryNode
	Value  any
}

func NewBinarySearchTree(f func(a, b any) int) *BinarySearchTree {
	b := &BinarySearchTree{cmp: f}
	return b
}

// Init 初始化二叉查找树
func (bst *BinarySearchTree) Init(f func(a, b any) int) {
	bst.cmp = f
}

// find 查找节点val，如果val不存在，则返回nil
func (bst *BinarySearchTree) Find(val any) bool {
	return bst.find(val) != nil
}

func (bst *BinarySearchTree) find(val any) *binaryNode {
	return bst.findFunc(bst.root, func(e *binaryNode) int {
		return bst.cmp(val, e.Value)
	})
}

func (bst *BinarySearchTree) findFunc(root *binaryNode, cmp func(root *binaryNode) int) *binaryNode {
	for root != nil {
		cmp := cmp(root)
		if cmp == 0 {
			// found it
			return root
		}
		if cmp < 0 {
			root = root.left
		} else {
			// cmp > 0
			root = root.right
		}
	}
	return nil
}

// FindMin 查找树中最小值节点
func (bst *BinarySearchTree) FindMin() (val any, ok bool) {
	if bst.root == nil {
		return nil, false
	}
	minval := bst.findMin(bst.root)
	if minval == nil {
		return nil, false
	}
	return minval.Value, true
}

// 搜索树 root 中最小值节点,root不能为空
func (bst *BinarySearchTree) findMin(root *binaryNode) *binaryNode {
	return bst.findFunc(root, func(e *binaryNode) int {
		if e.left == nil {
			return 0
		}
		return -1
	})
}

// FindMax 查找树中最大值节点
func (bst *BinarySearchTree) FindMax() (val any, ok bool) {
	if bst.root == nil {
		return nil, false
	}
	maxval := bst.findMax(bst.root)
	if maxval == nil {
		return nil, false
	}
	return maxval.Value, true
}

// 搜索树 root 中最大值节点,root不能为空
func (bst *BinarySearchTree) findMax(root *binaryNode) *binaryNode {
	return bst.findFunc(root, func(e *binaryNode) int {
		if e.right == nil {
			return 0
		}
		return 1
	})
}

// Insert 插入节点val，如果val已经存在，则忽略
func (bst *BinarySearchTree) Insert(val any) {
	e := &binaryNode{Value: val}
	if bst.root == nil {
		bst.root = e
		return
	}
	bst.insert(bst.root, e)
}

// Update 更新节点val的值，如果val不存在，则插入
func (bst *BinarySearchTree) Update(val any) {
	e := bst.find(val)
	if e != nil {
		e.Value = val
		return
	}
	bst.Insert(val)
}

// insert 插入节点n，如果n已经存在，则忽略
func (bst *BinarySearchTree) insert(root *binaryNode, n *binaryNode) *binaryNode {
	parent := root
	for parent != nil {
		cmp := bst.cmp(n.Value, parent.Value)
		if cmp == 0 {
			// n 已经存在
			return parent
		}
		if cmp < 0 {
			if parent.left == nil {
				parent.left = n
				n.parent = parent
				return n
			}
			parent = parent.left
		} else { // cmp > 0
			if parent.right == nil {
				parent.right = n
				n.parent = parent
				return n
			}
			parent = parent.right
		}
	}
	panic("insert error")
}

// Delete 删除节点val，如果val不存在，则忽略
func (bst *BinarySearchTree) Delete(val any) {
	target := bst.find(val)
	if target == nil {
		return
	}
	bst.delete(target)
}

// 删除节点 target
func (bst *BinarySearchTree) delete(target *binaryNode) {
	parent := target.parent
	if target.left == nil && target.right == nil {
		// 删除叶子节点
		if parent == nil {
			bst.root = nil
		} else if parent.left == target {
			parent.left = nil
		} else {
			parent.right = nil
		}
		return
	}
	if target.left != nil && target.right != nil {
		// 删除有两个孩子的节点,随机删除一个孩子
		b := rand.Intn(2)
		if b == 0 {
			// 删除右孩子中最小值节点
			min := bst.findMin(target.right)
			target.Value = min.Value
			bst.delete(min)
		} else {
			// 删除左孩子中最大值节点
			max := bst.findMax(target.left)
			target.Value = max.Value
			bst.delete(max)
		}
		return
	}
	// 删除只有一个孩子的节点
	if target.left != nil {
		if parent == nil {
			bst.root = target.left
		} else if parent.left == target {
			parent.left = target.left
		} else {
			parent.right = target.left
		}
		return
	} else {
		if parent == nil {
			bst.root = target.right
		} else if parent.left == target {
			parent.left = target.right
		} else {
			parent.right = target.right
		}
		return
	}
}

// Walk 遍历二叉查找树，如果f返回false，则停止遍历
func (bst *BinarySearchTree) Walk(f func(val any) bool) bool {
	return bst.walk(bst.root, f)
}

func (bst *BinarySearchTree) walk(root *binaryNode, f func(val any) bool) bool {
	if root == nil {
		return false
	}
	if root.left != nil {
		if !bst.walk(root.left, f) {
			return false
		}
	}
	if !f(root.Value) {
		return false
	}
	if root.right != nil {
		if !bst.walk(root.right, f) {
			return false
		}
	}
	return true
}

func (bst *BinarySearchTree) Slice() []any {
	var s []any
	bst.Walk(func(val any) bool {
		s = append(s, val)
		return true
	})
	return s
}
