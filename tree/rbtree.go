package tree

import "math/rand"

// 参考<<算法导论>>中红黑树
//
// 红黑树是一种自平衡二叉查找树，它可以在O(log n)时间内完成插入、删除和查找操作。
// 红黑树具有以下性质：
// 1. 每个节点要么是红色，要么是黑色。
// 2. 根节点是黑色。
// 3. 每个叶子节点（NIL节点，空节点）是黑色。
// 4. 如果一个节点是红色的，则它的两个子节点都是黑色的。
// 5. 对于每个节点，从该节点到其所有后代叶子节点的简单路径上，均包含相同数目的黑色节点。
// 红黑树的应用场景包括数据库索引、文件系统、路由表等。
//
// 维持平衡：
// 1. 左旋
// 2. 右旋
// 3. 重新着色
//
// 插入操作：
// 1. 插入节点为红色
// 2. 插入节点为根节点，直接着为黑色
// 3. 插入节点的父节点为黑色，直接插入
// 4. 插入节点的父节点为红色，叔叔节点为红色，重新着色
// 5. 插入节点的父节点为红色，叔叔节点为黑色，根据父节点和插入节点的相对位置进行旋转和重新着色
//
// 删除操作：
// 1. 删除节点为红色，直接删除
// 2. 删除节点为黑色，兄弟节点为红色，旋转和重新着色
// 3. 删除节点为黑色，兄弟节点为黑色，兄弟节点的子节点为黑色，旋转和重新着色
// 4. 删除节点为黑色，兄弟节点为黑色，兄弟节点的子节点为红色，旋转和重新着色
//
// 下面展示一颗红黑树，节点用(val,color)表示，其中val为节点的值，color为节点的颜色，黑色用B表示，红色用R表示。
//                (10,B)
//              /        \
//           (5,R)       (15,R)
//         /       \         \
//     (2,B)      (7,B)      (18,B)
//        \       /
//       (3,R)  (6,R)
//
// 旋转情况与步骤：
// 1. 左旋：将节点x的右子节点y变为x的父节点，将y的左子节点变为x的右子节点
//   左旋前                  左旋后
//    x                        y
//  /   \                    /   \
// a     y        =>        x     c
//     /   \              /   \
//    b     c            a     b
//
// 2. 右旋：将节点x的左子节点y变为x的父节点，将y的右子节点变为x的左子节点
//
//       右旋前                  右旋后
//        x                        y
//      /   \                    /   \
//     y     c        =>        a     x
//   /   \                          /   \
//  a     b                        b     c
//
type RBTree struct {
	cmp  func(a, b any) int
	root *RBNode
}

type RBNode struct {
	color  RBTreeColor // true:红色，false:黑色
	parent *RBNode
	left   *RBNode
	right  *RBNode
	Value  any
}

type RBTreeColor bool

const (
	ColorRed   RBTreeColor = true
	ColorBlack RBTreeColor = false
)

func NewRBTree(fn func(a, b any) int) Tree {
	return &RBTree{cmp: fn}
}

func (t *RBTree) Init(fn func(a, b any) int) {
	t.cmp = fn
}

// RotateLeft 左旋,将节点x的右子节点y变为x的父节点，将y的左子节点变为x的右子节点
// 左旋前                  左旋后
//     x                        y
//   /   \                    /   \
//  a     y        =>        x     c
//      /   \              /   \
//     b     c            a     b
//
// 返回旋转后的节点 y
func (rb *RBTree) RotateLeft(x *RBNode) *RBNode {
	y := x.right
	x.right = y.left
	if y.left != nil {
		y.left.parent = x
	}
	y.parent = x.parent
	if x.parent == nil {
		rb.root = y
	} else if x == x.parent.left {
		x.parent.left = y
	} else {
		x.parent.right = y
	}
	y.left = x
	x.parent = y
	return y
}

// RotateRight 右旋，将节点x的左子节点y变为x的父节点，将y的右子节点变为x的左子节点
//       右旋前                  右旋后
//        x                        y
//      /   \                    /   \
//     y     c        =>        a     x
//   /   \                          /   \
//  a     b                        b     c
//
// 返回旋转后的节点 y
func (rb *RBTree) RotateRight(x *RBNode) *RBNode {
	y := x.left
	x.left = y.right
	if y.right != nil {
		y.right.parent = x
	}
	y.parent = x.parent
	if x.parent == nil {
		rb.root = y
	} else if x == x.parent.right {
		x.parent.right = y
	} else {
		x.parent.left = y
	}
	y.right = x
	x.parent = y
	return y
}

func (rb *RBTree) Insert(value any) {
	rb.insert(&RBNode{Value: value})
}

// Insert 插入节点
func (rb *RBTree) insert(z *RBNode) *RBNode {
	var y *RBNode
	x := rb.root
	for x != nil {
		y = x
		if rb.cmp(z.Value, x.Value) < 0 {
			x = x.left
		} else {
			x = x.right
		}
	}
	z.parent = y
	if y == nil {
		rb.root = z
	} else if rb.cmp(z.Value, y.Value) < 0 {
		y.left = z
	} else {
		y.right = z
	}
	z.left = nil
	z.right = nil
	z.color = ColorRed
	rb.insertFixUp(z)
	return z
}

// insertFixUp 修复从 z 节点向上到根节点的路径中所有节点的平衡性
// 分3中情况:
// 1. z 父节点的兄弟 y 是红色
// 2. z 父节点的兄弟 y 是黑色，且 z 是父节点的右节点
// 3. z 父节点的兄弟 y 是黑色，且 z 是父节点的左节点
func (rb *RBTree) insertFixUp(z *RBNode) {
	for z.parent.color == ColorRed {
		x := z.parent
		if x == x.parent.left {
			y := x.parent.right //uncl
			//  1. 父节点的兄弟是红色，
			//
			//  图示：
			//       p          ->            p(R)
			//     /   \                     /   \
			//    x(R)  y(R)                x(B)  y(B)
			//   /                         /
			//  z(R)                      z(R)
			if y != nil && y.color == ColorRed {
				x.color = ColorBlack
				y.color = ColorBlack
				x.parent.color = ColorRed
				z = x.parent
				continue
			} else if z == x.right {
				// 2. 父节点的兄弟不是红色
				// 2.1 z是父节点的右节点情况，
				// 图示：
				//       p          ->             p(R)          ->             p(R)
				//     /   \                       /   \                       /    \
				//    x(R)  m                    xz(R)  m                     z(R)   m
				//   /  \                       /  \                         /    \
				//  C   z(R)                  C(R)  z(R)                    xz(R)
				//
				z = z.parent     // xz
				rb.RotateLeft(z) // z = xz(R)位置
			}
			// 2.2. z是父节点的左节点情况，
			// 图示：
			//            p             ->             p(R)          ->              x(B)
			//          /    \                        /    \                        /    \
			//        x(R)    m                     x(B)    m                      z(R)   p(R)
			//       /    \                         /    \                               /  \
			//      z(R)  oy                       z(R)  oy                             oy   m
			//
			x.color = ColorBlack
			x.parent.color = ColorRed
			rb.RotateRight(x.parent)
		} else {
			// x = parent.right
			y := x.parent.left
			if y != nil && y.color == ColorRed {
				x.color = ColorBlack
				y.color = ColorBlack
				x.parent.color = ColorRed
				z = x.parent
				continue
			} else if z == x.left {
				z = z.parent
				rb.RotateRight(z)
			}
			x.color = ColorBlack
			x.parent.color = ColorRed
			rb.RotateLeft(x.parent)
		}
	}
	rb.root.color = ColorBlack
}

// Delete 删除节点z
func (rb *RBTree) Delete(val any) {
	node := rb.find(val)
	if node == nil {
		return
	}
	rb.delete(node)
}

// delete 删除节点z
// 1. z有两个子节点，找到z的后继节点，用后继节点的值替换z的值，然后删除后继节点
// 2. z只有一个子节点，直接删除z，并将z的子节点替换z的位置
// 3. z没有子节点，直接删除z
func (rb *RBTree) delete(z *RBNode) {
	y := z
	var x *RBNode
	yc := y.color // y改变前的颜色
	if z.left == nil {
		x = z.right
		// 若没有右子节点，x = nil,用x替换z相当于直接删除了z
		// 若右子节点存在，用右子节点替换z
		rb.transplant(z, x)
	} else if z.right == nil {
		x = z.left
		// 没有右子节点，用左子节点替换z
		rb.transplant(z, x)
	} else {
		// z有两个子节点，找到z的后继节点，用后继节点的值替换z的值，然后删除后继节点
		if rand.Intn(2) == 0 {
			// 用右子树的最小值替换z
			y = rb.findMin(z.right)
			yc = y.color
			x = y.right
			if y.parent == z {
				x.parent = y // 是否多余？
			} else {
				rb.transplant(y, y.right)
				y.right = x
				y.right.parent = y
			}
			rb.transplant(z, y)
			// y 是z的后继，所以y没有左子节点
			// 这里的y.left可以直接赋值
			y.left = z.left
			y.left.parent = y
			y.color = z.color
		} else {
			// 用左子树的最大值替换z
			y = rb.findMax(z.left)
			yc = y.color // 后继节点(叶子) y 改变前的颜色
			x = y.left
			if y.parent == z {
				x.parent = y
			} else {
				rb.transplant(y, x)
				y.left = z.left
				y.left.parent = y
			}
			rb.transplant(z, y)
			y.right = z.right
			y.right.parent = y
			y.color = z.color // y代替了z，所以y的颜色和z的颜色一样
		}
	}
	if yc == ColorBlack {
		rb.delectFixup(x)
	}
}

// 节点x的颜色为黑色，调整 x节点向上到根节点的路径中所有节点的平衡性
// 分4中情况：
// 1. x 的兄弟节点 w 是红色，将 w 变为黑色，然后对父节点 p 进行左旋.
// 2. x 的兄弟节点 w 是黑色，且兄弟节点的两个子节点都是黑色，将 w 变红色到情况1
// 3. x 的兄弟节点 w 是黑色，且 w 右孩子是黑色，左子节点是红色，将兄弟节点的左子节点变为黑色，兄弟节点变为红色，然后对兄弟节点进行右旋
// 4. x 的兄弟节点 w 是黑色，且 w 左孩子是红色，右子节点是黑色，将兄弟节点的右子节点变为黑色，兄弟节点变为红色，然后对父节点进行左旋
// p()表示红色或者黑色都行，图示：
// 1. x 的兄弟节点 w 是红色。将 w 变为黑色，p节点变成红色，然后对 x 父节点 p 进行左旋
//                            p(B)          ->               w(B)
//                          /     \                         /    \
//                       x(B)      w(R)                   p(R)    n(B)
//                                /   \                 /   \
//                              m(B)  n(B)            x(B)  m(B)
//
// 2. x 的兄弟节点 w 是黑色，且 w 的两个子节点都是黑色.将 w 变红色,再以p()为起点，继续向上调整
//                            p()       ->  情况1  ->          p()
//                          /     \                          /    \
//                       x(B)      w(B)                     x(B)   w(R)
//                                /   \                           /   \
//                              m(B)  n(B)                      m(B)  n(B)
//
// 3. x 的兄弟节点 w 是黑色，且 w 左孩子是红色，右孩子是黑色.
// 将 w 左孩子变黑色，w 变红色，然后对 w 进行右旋
//                            p()           ->                p()
//                          /     \                         /    \
//                       x(B)      w(B)                   x(B)    m(B)
//                                /   \                            \
//                              m(R)  n(B)                          w(R)
//                                                                   \
//                                                                    n(B)
//
// 4. x 的兄弟节点 w 是黑色，且 w 右子节点是红色
// 将 w 颜色变成 x 的父节点颜色，x 的父节点变成黑色，w 的右子节点变成黑色，然后对 x 的父节点进行左旋
//                            p()          ->                w()
//                          /     \                         /    \
//                       x(B)      w(B)                   p(B)    n(B)
//                                /   \                  /   \
//                              m()  n(R)              x(B)  m()
//
func (rb *RBTree) delectFixup(x *RBNode) {
	var w, p *RBNode
	for x != rb.root && x.color == ColorBlack {
		p = x.parent
		if x == p.left {
			w = p.right
			// 1. 将 w 变为黑色，p节点变成红色，然后对 x 父节点 p 进行左旋
			if w.color == ColorRed {
				w.color = ColorBlack
				p.color = ColorRed
				rb.RotateLeft(p)
				w = p.left
			}
			// 2.  w 的两个子节点都是黑色.将 w 变红色,x = p 循环到情况1
			if w.left.color == ColorBlack && w.right.color == ColorBlack {
				w.color = ColorRed
				x = p
			} else if w.right.color == ColorBlack {
				// 3. x 的兄弟节点 w 是黑色，且 w 左孩子是红色，右孩子是黑色.
				// 将 w 左孩子变黑色，w 变红色，然后对 w 进行右旋
				w.left.color = ColorBlack
				w.color = ColorRed
				rb.RotateRight(w)
			}
			// 4. x 的兄弟节点 w 是黑色，且 w 右子节点是红色
			// 将 w 颜色变成 x 的父节点颜色，x 的父节点变成黑色，w 的右子节点变成黑色，然后对 x 的父节点进行左旋
			w.color = p.color
			p.color = ColorBlack
			w.right.color = ColorBlack
			rb.RotateLeft(p)
			x = rb.root
		} else {
			w = p.left
			if w.color == ColorRed {
				w.color = ColorBlack
				p.color = ColorRed
				rb.RotateRight(p)
				w = p.right
			}
			if w.right.color == ColorBlack && w.left.color == ColorBlack {
				w.color = ColorRed
				x = p
			} else if w.left.color == ColorBlack {
				w.right.color = ColorBlack
				w.color = ColorRed
				rb.RotateLeft(w)
			}
			w.color = p.color
			p.color = ColorBlack
			w.left.color = ColorBlack
			rb.RotateRight(p)
			x = rb.root
		}
	}
	x.color = ColorBlack
}

// Transplant 替换节点,将节点u替换为v,即是删除了u节点，将v节点放到u的位置
// 如果 v 节点是空节点，相当于直接删除了 u 节点
func (rb *RBTree) transplant(u, v *RBNode) {
	if u.parent == nil {
		rb.root = v
	} else if u == u.parent.left {
		u.parent.left = v
	} else {
		u.parent.right = v
	}
	if v != nil {
		v.parent = u.parent
	}
}

// FindMin 查找最小节点
func (rb *RBTree) findMin(root *RBNode) *RBNode {
	return rb.findFunc(root, func(node *RBNode) int {
		if node.left == nil {
			return 0
		}
		return -1
	})
}

func (rb *RBTree) findMax(root *RBNode) *RBNode {
	return rb.findFunc(root, func(node *RBNode) int {
		if node.right == nil {
			return 0
		}
		return 1
	})
}

func (rb *RBTree) find(key any) *RBNode {
	return rb.findFunc(rb.root, func(node *RBNode) int {
		return rb.cmp(key, node.Value)
	})
}

// 查找节点，从 root 节点开始向下查找，返回第一个满足 cmpFn == 0 的节点
func (rb *RBTree) findFunc(root *RBNode, cmpFn func(*RBNode) int) *RBNode {
	for root != nil {
		res := cmpFn(root)
		if res == 0 {
			// found it
			return root
		}
		if res < 0 {
			root = root.left
		} else {
			// cmp > 0
			root = root.right
		}
	}
	return nil
}

func (rb *RBTree) Find(val any) bool {
	return rb.find(val) != nil
}

func (rb *RBTree) FindMin() (val any, ok bool) {
	node := rb.findMin(rb.root)
	if node == nil {
		return nil, false
	}
	return node.Value, true
}

func (rb *RBTree) FindMax() (val any, ok bool) {
	node := rb.findMax(rb.root)
	if node == nil {
		return nil, false
	}
	return node.Value, true
}
func (rb *RBTree) Walk(fn func(val any) bool) {
	rb.walkFunc(rb.root, fn)
}

func (rb *RBTree) walkFunc(root *RBNode, fn func(val any) bool) {
	if root == nil {
		return
	}
	rb.walkFunc(root.left, fn)
	if !fn(root.Value) {
		return
	}
	rb.walkFunc(root.right, fn)
}
