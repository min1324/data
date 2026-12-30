package tree

import "math/rand"

// AVLTree 平衡二叉树，每个节点的左子树和右子树的高度差不超过1.
// 插入、删除、查找操作的时间复杂度都是O(logn)。
// AVLTree的实现基于二叉搜索树，但每次插入或删除节点后，都会检查树的平衡性，并在必要时进行旋转操作以保持树的平衡。
// 失衡的具体情况有四种：
// 1. LL失衡，即插入节点在失衡节点的儿子的左子树中，此时需要进行右旋操作。
// 2. RR失衡，即插入节点在失衡节点的儿子的右子树中，此时需要进行左旋操作。
// 3. LR失衡，即插入节点在失衡节点的左儿子的右子树中，此时需要进行左旋操作，然后再进行右旋操作。
// 4. RL失衡，即插入节点在失衡节点的右儿子的左子树中，此时需要进行右旋操作，然后再进行左旋操作。
// 失衡点是：插入或删除节点后，导致树失衡的节点。
// 例如下列图，插入节点后，导致节点5失衡，节点5就是失衡点，以及旋转修复后的图。
//
// LL失衡：			-> 			修复后图：
//			5					    3
//		   / \					   / \
//		  3   6					  2    5
//		 / \					 /    / \
//		2   4					1    4   6
//	   /
//	  1
//
// RR失衡：			-> 			修复后图：
//			3				     5
//		   / \				    / \
//		  2   5				   3    6
//			 / \   			  / \    \
//			4   6			 2   4    7
//				 \
//				  7
//
// LR失衡：			->			先左单旋操作	->	    最后右单旋
//			5				       5				    3
//		   / \				     /  \				   /  \
//		  2   6				    3    6				  2    6
//		 / \				   / \    				 /    / \
//		1   3				  2   4   				1    4   5
//			 \				 /
//			  4				1
//
// RL失衡：			->			先右单旋操作	->	    最后左单旋
//            3                     3                     5
//           / \                   / \                   / \
//          2   6                 2   5                 3   6
//             / \                   / \               / \   \
//            5   7                 4   6             2   4   7
//           /                           \
//          4                             7
//
// 什么时候判断失衡：
// 在插入或删除节点后，判断当前节点是否失衡，如果失衡，则向上回溯，直到找到一个不失衡的节点，然后从该节点开始进行旋转操作。
//
// 用途：AVL树广泛应用于数据库、文件系统、路由器等需要频繁进行插入、删除、查找操作的场景。
// 例如，Linux内核中的虚拟内存管理就使用了AVL树来管理页表。
//
type AVLTree struct {
	cmp  func(a, b any) int // 比较函数,返回值: -1: a < b, 0: a == b, 1: a > b
	root *avlNode
}

type avlNode struct {
	left   *avlNode
	right  *avlNode
	height int
	Value  any
}

// Height 获取节点root的高度
func (n *avlNode) Height() int {
	if n == nil {
		return 0
	}
	return n.height
}

func (n *avlNode) updateHeight() {
	n.height = max(n.left.Height(), n.right.Height()) + 1
}

// NewAVLTree 创建一个AVL树
func NewAVLTree(fn func(a, b any) int) Tree {
	return &AVLTree{cmp: fn}
}

// Init 初始化AVL树
func (avl *AVLTree) Init(fn func(a, b any) int) {
	avl.cmp = fn
}

// RotateRight 右旋,返回旋转后的根节点
// LL失衡时调用，k5为失衡节点，k3为k5的左子节点
// 具体步骤：
// 1. k3的右子节点成为k5的左子节点
// 2. k5成为k3的右子节点
// 3. 更新k5和k3的高度
//
// LL失衡：			-> 			修复后图：
//			5					    3
//		   / \					   / \
//		  3   6					  2    5
//		 / \					 /    / \
//		2   4					1    4   6
//	   /
//	  1
//
// 失衡数组为：  [5, 6, 3, 2, 4, 1]
// 调整先序数组：[3, 2, 1, 5, 4, 6]
func (avl *AVLTree) RotateRight(k5 *avlNode) *avlNode {
	k3 := k5.left
	k5.left = k3.right
	k3.right = k5
	k5.updateHeight()
	k3.updateHeight()
	// k5.height = max(k5.left.Height(), k5.right.Height()) + 1
	// k3.height = max(k3.left.Height(), k5.Height()) + 1
	return k3
}

// RotateLeft 左旋,返回旋转后的根节点
// RR失衡时调用，k3为失衡节点，k5为k3的右子节点
// 具体步骤：
// 1. k5的左子节点成为k3的右子节点
// 2. k3成为k5的左子节点
// 3. 更新k3和k5的高度
//
// RR失衡：			-> 			修复后图：
//			3				     5
//		   / \				    / \
//		  2   5				   3    6
//			 / \   			  / \    \
//			4   6			 2   4    7
//				 \
//				  7
//
// 失衡数组为：  [3, 2, 5, 4, 6, 7]
// 调整先序数组：[5, 3, 2, 4, 6, 7]
func (avl *AVLTree) RotateLeft(k3 *avlNode) *avlNode {
	k5 := k3.right
	k3.right = k5.left
	k5.left = k3
	// 先更新k3的高度
	k3.updateHeight()
	k5.updateHeight()
	// k3.height = max(k3.left.Height(), k3.right.Height()) + 1
	// k5.height = max(k5.right.Height(), k3.height) + 1
	return k5
}

// RotateLeftRight 先左旋后右旋,返回旋转后的根节点
// LR失衡时调用，k5为失衡节点,k2为k5的左子节点，k3为k2的右子节点
// 具体步骤：
// 1. 先对k2进行左旋，使k3成为k2的父节点
// 2. 将k3作为k5的左子节点
// 3. 再对k5进行右旋，使k3成为k5的父节点
//
// LR失衡：			->			先左单旋操作	->	    最后右单旋
//			5				       5				    3
//		   / \				     /  \				   /  \
//		  2   6				    3    6				  2    5
//		 / \				   / \    				 /    / \
//		1   3				  2   4   				1    4   6
//			 \				 /
//			  4				1
//
// 失衡数组为：[5, 6, 2, 1, 3, 4]
// 调整先序数组：[3, 2, 1, 5, 4, 6]
func (avl *AVLTree) RotateLeftRight(k5 *avlNode) *avlNode {
	k2 := k5.left
	// k3 := avl.RotateLeft(k2)
	// k5.left = k3
	k5.left = avl.RotateLeft(k2)
	return avl.RotateRight(k5)
}

// RotateRightLeft 先右旋后左旋,返回旋转后的根节点
// RL失衡时调用，k3为失衡节点，k6为k3的右子节点，k5为k6的左子节点
// 具体步骤：
// 1. 先对k6进行右旋，使k5成为k6的父节点
// 2. 将k5作为k3的右子节点
// 3. 再对k3进行左旋，使k5成为k3的父节点
//
// RL失衡：			->			先右单旋操作	->	    最后左单旋
//            3                     3                     5
//           / \                   / \                   / \
//          2   6                 2   5                 3   6
//             / \                   / \               / \   \
//            5   7                 4   6             2   4   7
//           /                           \
//          4                             7
//
// 失衡数组为：[3, 2, 6, 5, 7, 4]
// 调整先序数组：[5, 3, 2, 4, 6, 7]
func (avl *AVLTree) RotateRightLeft(k3 *avlNode) *avlNode {
	k6 := k3.right
	// k5 := avl.RotateRight(k6)
	// k3.right = k5
	k3.right = avl.RotateRight(k6)
	return avl.RotateLeft(k3)
}

// Insert 插入节点
func (avl *AVLTree) Insert(value any) {
	e := &avlNode{Value: value, height: 1}
	avl.root = avl.insert(avl.root, e)
}

// insert 插入节点,返回插入后的根节点
func (avl *AVLTree) insert(root, elem *avlNode) *avlNode {
	if root == nil {
		return elem
	}
	cmp := avl.cmp(elem.Value, root.Value)
	if cmp == 0 {
		return root
	}
	// 左子树中
	if cmp < 0 {
		root.left = avl.insert(root.left, elem)
		if root.left.Height()-root.right.Height() == 2 {
			if avl.cmp(elem.Value, root.left.Value) < 0 {
				root = avl.RotateRight(root)
			} else {
				root = avl.RotateLeftRight(root)
			}
		}
	} else {
		root.right = avl.insert(root.right, elem)
		if root.right.Height()-root.left.Height() == 2 {
			if avl.cmp(elem.Value, root.right.Value) > 0 {
				root = avl.RotateLeft(root)
			} else {
				root = avl.RotateRightLeft(root)
			}
		}
	}
	// root.height = max(root.left.Height(), root.right.Height()) + 1
	root.updateHeight()
	return root
}

func (avl *AVLTree) findFunc(root *avlNode, cmp func(root *avlNode) int) *avlNode {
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

// Delete 删除节点
// 步骤:
// 1. 查找要删除的节点
// 2. 删除节点
// 3. 重新平衡树
func (avl *AVLTree) Delete(value any) {
	avl.root = avl.delete(avl.root, value)
}

func (avl *AVLTree) delete(root *avlNode, value any) *avlNode {
	if root == nil {
		return nil
	}
	cmp := avl.cmp(value, root.Value)
	if cmp < 0 {
		// 向左子树递归查找
		root.left = avl.delete(root.left, value)
		// 左子树删除后，判断右子树是否失衡
		if root.right.Height()-root.left.Height() == 2 {
			// 右子树失衡，需要旋转,根据平衡因子来决定旋转方向
			if root.right.right.Height() >= root.right.left.Height() {
				// RR 失衡
				root = avl.RotateLeft(root)
			} else {
				// RL 失衡
				root = avl.RotateRightLeft(root)
			}
		}
	}
	if cmp > 0 {
		// 向右子树递归查找
		root.right = avl.delete(root.right, value)
		// 删除右子树，判断左子树是否失衡
		if root.left.Height()-root.right.Height() == 2 {
			if root.left.left.Height() >= root.left.right.Height() {
				// LL 失衡
				root = avl.RotateRight(root)
			} else {
				// LR 失衡
				root = avl.RotateLeftRight(root)
			}
		}
	}
	if cmp == 0 {
		if root.left == nil {
			return root.right
		}
		if root.right == nil {
			return root.left
		}
		cmp := root.left.Height() - root.right.Height()
		if cmp == 0 {
			// 左右子树高度相等,则随机选择一个子节点作为新的根节点
			if rand.Intn(2) == 0 {
				cmp = 1
			} else {
				cmp = -1
			}
		}
		if cmp > 0 {
			// 左子树高，则从左子树中找到最大节点，替换当前节点
			maxNode := avl.findMax(root.left)
			root.Value = maxNode.Value
			root.left = avl.delete(root.left, maxNode.Value)
		} else {
			// 右子树高，则从右子树中找到最小节点，替换当前节点
			minNode := avl.findMin(root.right)
			root.Value = minNode.Value
			root.right = avl.delete(root.right, minNode.Value)
		}
	}
	// root.height = max(root.left.Height(), root.right.Height()) + 1
	root.updateHeight()
	return root
}

func (avl *AVLTree) FindMin() (val any, ok bool) {
	node := avl.findMin(avl.root)
	if node == nil {
		return nil, false
	}
	return node.Value, true
}

func (avl *AVLTree) FindMax() (val any, ok bool) {
	node := avl.findMax(avl.root)
	if node == nil {
		return nil, false
	}
	return node.Value, true
}

func (avl *AVLTree) findMin(root *avlNode) *avlNode {
	return avl.findFunc(root, func(e *avlNode) int {
		if e.left == nil {
			return 0
		}
		return -1
	})
}

func (avl *AVLTree) findMax(root *avlNode) *avlNode {
	return avl.findFunc(root, func(e *avlNode) int {
		if e.right == nil {
			return 0
		}
		return 1
	})
}

// Find 查找节点是否存在
func (avl *AVLTree) Find(value any) bool {
	return avl.find(avl.root, value) != nil
}

func (avl *AVLTree) find(root *avlNode, value any) *avlNode {
	if root == nil {
		return nil
	}
	cmp := avl.cmp(value, root.Value)
	if cmp == 0 {
		return root
	}
	if cmp < 0 {
		return avl.find(root.left, value)
	}
	return avl.find(root.right, value)
}

// Walk 遍历树,fn返回false时停止遍历
func (avl *AVLTree) Walk(fn func(value any) bool) {
	avl.inOrderWalk(avl.root, fn)
}

func (avl *AVLTree) Slice() []any {
	res := make([]any, 0)
	avl.Walk(func(value any) bool {
		res = append(res, value)
		return true
	})
	return res
}

// // 先序遍历
// // 根节点 -> 左子树 -> 右子树
// func (avl *AVLTree) PreOrderWalk(fn func(value any) bool) {
// 	avl.preOrderWalk(avl.root, fn)
// }

// func (avl *AVLTree) preOrderWalk(root *avlNode, fn func(value any) bool) bool {
// 	if root == nil {
// 		return true
// 	}
// 	if !fn(root.Value) {
// 		return false
// 	}
// 	if !avl.preOrderWalk(root.left, fn) {
// 		return false
// 	}
// 	if !avl.preOrderWalk(root.right, fn) {
// 		return false
// 	}
// 	return true
// }

// // 中序遍历
// // 左子树 -> 根节点 -> 右子树
// func (avl *AVLTree) InOrderWalk(fn func(value any) bool) {
// 	avl.inOrderWalk(avl.root, fn)
// }

func (avl *AVLTree) inOrderWalk(root *avlNode, fn func(value any) bool) bool {
	if root == nil {
		return true
	}
	if !avl.inOrderWalk(root.left, fn) {
		return false
	}
	if !fn(root.Value) {
		return false
	}
	if !avl.inOrderWalk(root.right, fn) {
		return false
	}
	return true
}

// // 后序遍历
// // 左子树 -> 右子树 -> 根节点
// func (avl *AVLTree) PostOrderWalk(fn func(value any) bool) {
// 	avl.postOrderWalk(avl.root, fn)

// }

// func (avl *AVLTree) postOrderWalk(root *avlNode, fn func(value any) bool) bool {
// 	if root == nil {
// 		return true
// 	}
// 	if !avl.postOrderWalk(root.left, fn) {
// 		return false
// 	}
// 	if !avl.postOrderWalk(root.right, fn) {
// 		return false
// 	}
// 	if !fn(root.Value) {
// 		return false
// 	}
// 	return true
// }
