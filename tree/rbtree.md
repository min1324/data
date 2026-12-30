# 红黑树 (RBTree) API 说明文档

## 概述

`RBTree` 是一种自平衡二叉查找树的 Go 语言实现。它参考了《算法导论》中的经典红黑树算法，通过引入**全局哨兵节点 (`nilNode`)** 来统一处理边界条件，避免了繁琐的空指针判断，保证了代码的健壮性和执行效率。

红黑树可以在 O(log n) 的时间复杂度内完成插入、删除和查找操作，广泛应用于数据库索引、文件系统、路由表等需要高效动态查找的场景。

## 红黑树性质

本实现严格遵循以下 5 条红黑树性质：

1. 每个节点要么是红色，要么是黑色。
2. 根节点是黑色。
3. 每个叶子节点（`nilNode` 哨兵节点）是黑色。
4. 如果一个节点是红色的，则它的两个子节点都是黑色的。
5. 对于每个节点，从该节点到其所有后代叶子节点的简单路径上，均包含相同数目的黑色节点。

## 核心数据结构

### `RBTree`

红黑树的主结构，维护树的根节点和比较函数。

```go
type RBTree struct {
    cmp  func(a, b any) int // 用户自定义的比较函数
    root *RBNode            // 指向树的根节点
}
```

### `RBNode`

红黑树的节点结构。

```go
type RBNode struct {
    color  RBTreeColor // 节点颜色 (ColorRed 或 ColorBlack)
    parent *RBNode     // 父节点指针
    left   *RBNode     // 左子节点指针
    right  *RBNode     // 右子节点指针
    Value  any         // 节点存储的数据
}
```

## API 列表

### 1. 实例化与初始化

#### `NewRBTree`

```go
func NewRBTree(fn func(a, b any) int) Tree
```

创建并返回一个新的红黑树实例。

- **参数**：
  - `fn`: 节点值的比较函数。需满足规范：返回负数表示 `a < b`，`0` 表示 `a == b`，正数表示 `a > b`。
- **返回值**：返回初始化好的 `Tree` 接口实例。

#### `Init`

```go
func (t *RBTree) Init(fn func(a, b any) int)
```

重置或初始化红黑树的比较函数，并将根节点重置为哨兵节点。

---

### 2. 数据操作

#### `Insert`

```go
func (rb *RBTree) Insert(value any)
```

向红黑树中插入一个值。

- **行为说明**：
  - 插入节点初始为红色。
  - **如果树中已存在相同值（比较函数返回 0）的节点，则不会执行插入操作**。
  - 插入后自动调用 `insertFixUp` 修复树的平衡性。

#### `Delete`

```go
func (rb *RBTree) Delete(val any)
```

从红黑树中删除指定值对应的节点。

- **行为说明**：
  - 如果未找到对应值的节点，则什么都不做。
  - 如果被删除的节点有两个子节点，会随机选择用右子树的最小值或左子树的最大值来替换它，以保持树的随机平衡性。
  - 删除黑色节点后自动调用 `delectFixup` 修复树的平衡性。

---

### 3. 查询操作

#### `Find`

```go
func (rb *RBTree) Find(val any) bool
```

判断指定值是否存在于红黑树中。

- **返回值**：存在返回 `true`，否则返回 `false`。

#### `FindMin`

```go
func (rb *RBTree) FindMin() (val any, ok bool)
```

查找树中值最小的节点。

- **返回值**：
  - `val`: 最小节点的值。
  - `ok`: 如果树为空返回 `false`，否则返回 `true`。

#### `FindMax`

```go
func (rb *RBTree) FindMax() (val any, ok bool)
```

查找树中值最大的节点。

- **返回值**：
  - `val`: 最大节点的值。
  - `ok`: 如果树为空返回 `false`，否则返回 `true`。

---

### 4. 遍历操作

#### `Walk`

```go
func (rb *RBTree) Walk(fn func(val any) bool)
```

以**中序遍历**（左子树 -> 根节点 -> 右子树）的顺序遍历整棵树。

- **参数**：
  - `fn`: 对每个节点的值调用的回调函数。如果 `fn` 返回 `false`，则立即终止遍历。

---

## 使用示例

```go
package main

import (
	"fmt"
)

// 定义比较函数
func intComparator(a, b any) int {
	ia := a.(int)
	ib := b.(int)
	if ia < ib {
		return -1
	} else if ia > ib {
		return 1
	}
	return 0
}

func main() {
	// 1. 创建红黑树
	tree := NewRBTree(intComparator)

	// 2. 插入数据
	values := []int{10, 5, 15, 3, 7, 12, 18}
	for _, v := range values {
		tree.Insert(v)
	}

	// 3. 查找数据
	fmt.Println("查找 7:", tree.Find(7))   // 输出: true
	fmt.Println("查找 20:", tree.Find(20)) // 输出: false

	// 4. 获取最值
	if minVal, ok := tree.FindMin(); ok {
		fmt.Println("最小值:", minVal) // 输出: 3
	}
	if maxVal, ok := tree.FindMax(); ok {
		fmt.Println("最大值:", maxVal) // 输出: 18
	}

	// 5. 遍历数据 (中序遍历，输出有序序列)
	fmt.Print("中序遍历: ")
	tree.Walk(func(val any) bool {
		fmt.Printf("%d ", val.(int))
		return true
	})
	fmt.Println() // 输出: 3 5 7 10 12 15 18

	// 6. 删除数据
	tree.Delete(10) // 删除根节点
	fmt.Println("删除 10 后查找:", tree.Find(10)) // 输出: false
}
```

---

## 内部核心机制 (供参考)

### 旋转操作

旋转是红黑树维持平衡的局部操作，不破坏二叉查找树的性质。

- **`RotateLeft(x *RBNode)`**: 将节点 `x` 的右子节点 `y` 提升为 `x` 的父节点，`y` 的左子树变为 `x` 的右子树。
- **`RotateRight(x *RBNode)`**: 将节点 `x` 的左子节点 `y` 提升为 `x` 的父节点，`y` 的右子树变为 `x` 的左子树。

### 平衡修复

- **`insertFixUp(z *RBNode)`**: 插入修复。处理 3 种情况（父节点在左/右，叔叔节点为红/黑，插入节点为内/外侧），通过重新着色和旋转恢复红黑树性质。
- **`delectFixup(x *RBNode)`**: 删除修复。处理 4 种情况（兄弟节点为红，兄弟节点及其子节点全黑，兄弟节点内侧子节点为红等），通过重新着色和旋转恢复黑高平衡。

### 哨兵节点 (`nilNode`)

本实现使用一个全局的黑色哨兵节点 `nilNode` 来代替所有的 `nil` 指针。所有新节点的 `left`、`right`、`parent` 初始均指向 `nilNode`。这极大地简化了代码逻辑，使得在检查节点颜色（如 `w.left.color`）时无需担心空指针异常。


