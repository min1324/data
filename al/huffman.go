package al

import (
	"strings"

	"github.com/min1324/data/heap"
)

// 赫夫曼算法

type huffmanNode struct {
	char  rune
	freq  int
	left  *huffmanNode
	right *huffmanNode
}

func BuildHuffmanTree(freqMap map[rune]int) *huffmanNode {
	h := heap.Type[*huffmanNode]{}
	h.Init(len(freqMap), func(a, b *huffmanNode) bool {
		return a.freq < b.freq
	})
	for char, freq := range freqMap {
		h.Push(&huffmanNode{
			char: char,
			freq: freq,
		})
	}
	for h.Len() > 1 {
		left, _ := h.Pop()
		right, _ := h.Pop()
		h.Push(&huffmanNode{
			left:  left,
			right: right,
			freq:  left.freq + right.freq,
		})
	}
	node, _ := h.Pop()
	return node
}

func GenerateCode(node *huffmanNode, code string, codes map[rune]string) {
	if node == nil {
		return
	}
	if node.left == nil && node.right == nil {
		codes[node.char] = code
		return
	}
	GenerateCode(node.left, code+"0", codes)
	GenerateCode(node.right, code+"1", codes)
}
func VerifyPrefixCode(codes map[rune]string) bool {
	for _, code := range codes {
		for _, otherCode := range codes {
			if code != otherCode && strings.HasPrefix(otherCode, code) {
				return false
			}
		}
	}
	return true
}

func HuffmanEncode(text string) string {
	freqMap := make(map[rune]int)
	for _, char := range text {
		freqMap[char]++
	}
	root := BuildHuffmanTree(freqMap)
	codes := make(map[rune]string)
	GenerateCode(root, "", codes)
	if !VerifyPrefixCode(codes) {
		panic("Generated codes are not prefix codes")
	}
	return ""
}

func HuffmanDecode(encodedText string, codes map[rune]string) string {
	decodedText := ""
	currentCode := ""
	for _, char := range encodedText {
		currentCode += string(char)
		for r, code := range codes {
			if code == currentCode {
				decodedText += string(r)
				currentCode = ""
				break
			}
		}
	}
	return decodedText
}

/*
哈夫曼算法是计算机科学中非常经典且实用的算法。

### 1. 哈夫曼算法简介

哈夫曼算法主要用于**数据压缩**，它由大卫·哈夫曼在1952年提出。其核心思想是：**根据字符出现的频率构建一棵最优二叉树（哈夫曼树）**，频率越高的字符，其在树中的路径越短（编码越短）；频率越低的字符，路径越长。这样就能保证整体编码后的总长度最短，且编码是**前缀码**（任何一个字符的编码都不是另一个字符编码的前缀），从而在解码时不会产生歧义。

### 2. 算法核心步骤

构建哈夫曼树的步骤非常直观，主要利用了**贪心算法**的思想：

1. **统计频率**：扫描待压缩的数据，统计每个字符出现的频率（或权重）。
2. **初始化森林**：将每个字符作为一个独立的叶子节点，构成一个森林（每个节点包含字符和频率）。
3. **合并节点（贪心）**：
   * 从森林中选出**频率最小的两个节点**。
   * 创建一个新的父节点，其频率等于这两个子节点频率之和。
   * 将这两个节点分别作为新父节点的左子节点和右子节点。
   * 将这两个节点从森林中移除，并将新父节点加入森林。
4. **重复步骤3**，直到森林中只剩下一棵树，这棵树就是哈夫曼树。
5. **生成编码**：从根节点出发，走向左子节点标记为 `0`，走向右子节点标记为 `1`（反之亦可），到达叶子节点的路径即为该字符的哈夫曼编码。

### 3. Go 语言代码实现

在 Go 语言中，实现哈夫曼树最方便的方式是使用**优先队列（最小堆）**。Go 标准库 `container/heap` 提供了堆接口，我们可以借此实现一个最小堆来高效地获取频率最小的节点。

下面是完整的、可执行的 Go 代码，包含构建哈夫曼树、生成编码以及验证前缀码的功能：

```go
package main

import (
	"container/heap"
	"fmt"
)

// HuffmanNode 定义哈夫曼树的节点结构
type HuffmanNode struct {
	char   rune        // 字符（仅叶子节点有效）
	freq   int         // 字符频率（权重）
	left   *HuffmanNode // 左子节点
	right  *HuffmanNode // 右子节点
}

// PriorityQueue 实现了 heap.Interface，用于构建最小堆
type PriorityQueue []*HuffmanNode

func (pq PriorityQueue) Len() int { return len(pq) }

// Less 决定堆的顺序，我们这里构建最小堆，所以频率小的排在前面
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].freq < pq[j].freq
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	item := x.(*HuffmanNode)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil // 避免内存泄漏
	*pq = old[0 : n-1]
	return item
}

// BuildHuffmanTree 构建哈夫曼树并返回根节点
// freqMap 是字符到频率的映射
func BuildHuffmanTree(freqMap map[rune]int) *HuffmanNode {
	pq := make(PriorityQueue, 0, len(freqMap))

	// 1. 初始化森林：将每个字符作为一个叶子节点加入最小堆
	for char, freq := range freqMap {
		pq = append(pq, &HuffmanNode{
			char: char,
			freq: freq,
		})
	}
	heap.Init(&pq)

	// 2. 循环合并节点，直到堆中只剩下一个节点（即根节点）
	for pq.Len() > 1 {
		// 取出频率最小的两个节点
		left := heap.Pop(&pq).(*HuffmanNode)
		right := heap.Pop(&pq).(*HuffmanNode)

		// 创建新的父节点
		parent := &HuffmanNode{
			char:  0, // 0 表示内部节点
			freq:  left.freq + right.freq,
			left:  left,
			right: right,
		}

		// 将新节点放入堆中
		heap.Push(&pq, parent)
	}

	// 堆中最后剩下的就是哈夫曼树的根节点
	return heap.Pop(&pq).(*HuffmanNode)
}

// GenerateCodes 递归遍历哈夫曼树生成编码表
func GenerateCodes(root *HuffmanNode, code string, codes map[rune]string) {
	if root == nil {
		return
	}

	// 如果是叶子节点，则记录编码
	if root.left == nil && root.right == nil {
		codes[root.char] = code
	}

	// 左走加 "0"，右走加 "1"
	GenerateCodes(root.left, code+"0", codes)
	GenerateCodes(root.right, code+"1", codes)
}

func main() {
	// 示例：统计一段文本中字符的频率
	text := "abracadabra"
	freqMap := make(map[rune]int)
	for _, char := range text {
		freqMap[char]++
	}

	fmt.Println("字符频率统计:")
	for char, freq := range freqMap {
		fmt.Printf("'%c': %d\n", char, freq)
	}

	// 构建哈夫曼树
	root := BuildHuffmanTree(freqMap)

	// 生成编码表
	codes := make(map[rune]string)
	GenerateCodes(root, "", codes)

	fmt.Println("\n哈夫曼编码表:")
	for char, code := range codes {
		fmt.Printf("'%c': %s\n", char, code)
	}

	// 模拟编码过程
	var encodedText string
	for _, char := range text {
		encodedText += codes[char]
	}
	fmt.Printf("\n原始文本: %s\n", text)
	fmt.Printf("编码后文本: %s\n", encodedText)
	fmt.Printf("原始大小: %d bits (假设每个字符8位)\n", len(text)*8)
	fmt.Printf("压缩后大小: %d bits\n", len(encodedText))
}
```

### 4. 算法复杂度分析

* **时间复杂度**：$O(N \log N)$，其中 $N$ 是不同字符的数量。每次从最小堆中取出和插入元素的时间复杂度为 $O(\log N)$，需要进行大约 $N-1$ 次合并操作。
* **空间复杂度**：$O(N)$，用于存储最小堆和最终构建的哈夫曼树节点。

### 5. 工作流程图

下面是构建哈夫曼树的工作流程图，使用了 Mermaid 语法：

```mermaid
flowchart TD
    Start(["**开始**: 输入字符频率表"]) --> Init["**初始化**: 将所有字符创建为叶子节点<br/>并放入最小堆"]
    Init --> Check{"**堆中节点数 > 1 ?**"}

    Check --> |"否"| Finish["**完成**: 堆中剩下的唯一节点即为哈夫曼树的根节点"]
    Finish --> END((**END**))

    Check --> |"是"| Pop["**出堆**: 取出频率最小的两个节点 left 和 right"]
    Pop --> Create["**创建新节点**: parent<br/>parent.freq = left.freq + right.freq<br/>parent.left = left<br/>parent.right = right"]
    Create --> Push["**入堆**: 将新创建的 parent 节点放入堆中"]
    Push --> Check
```

*/
