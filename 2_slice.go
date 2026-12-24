package main

import (
	"fmt"
	"slices"
	"unsafe"
)

func slice() {
	// ================= 1. Slice的创建与初始化 =================
	// 1.1 使用 []Type{} 直接创建并初始化（最常用）
	fruits := []string{"apple", "banana", "orange"}
	fmt.Println("初始切片 fruits:", fruits)

	// 1.2 使用 make 函数创建 (make([]Type, length, capacity))
	// length: 当前切片长度; capacity: 底层数组容量（可选）
	numbers := make([]int, 3, 5)
	fmt.Printf("make创建的 numbers: %v, 长度: %d, 容量: %d\n", numbers, len(numbers), cap(numbers))

	// 1.3 基于数组创建切片
	arr := [8]int{10, 20, 30, 40, 50, 60, 70, 80}
	subSlice := arr[1:6] // 包含索引1到6的元素 (左闭右开)
	fmt.Println("基于数组切片 subSlice:", subSlice)

	// ================= 2. Slice的基本操作 =================
	// 2.1 追加元素 (append)
	// 注意：append可能会返回一个新的切片，必须用原变量接收
	fruits = append(fruits, "grape", "mango", "pineapple", "kiwi", "strawberry", "blueberry")
	fmt.Println("追加后的 fruits:", fruits)

	// 2.2 切片截取
	oldPtr := unsafe.Pointer(&fruits[0])    // 获取切片第一个元素的指针
	old1Ptr := unsafe.Pointer(&fruits[1])   // 获取切片第二个元素的指针
	subFruits := fruits[1:6]                // 取索引1到6的元素
	newPrt := unsafe.Pointer(&subFruits[0]) // 获取截取后切片第一个元素的指针
	fmt.Println("截取的 subFruits:", subFruits)
	fmt.Printf("原切片指针: %p,%p 截取后切片指针: %p\n", oldPtr, &old1Ptr, newPrt)

	// 2.3 遍历切片
	for index, value := range fruits {
		fmt.Printf("  索引: %d, 值: %s\n", index, value)
	}

	// ================= 3. 元素删除 =================
	// Go没有内置的remove方法，通常利用append和切片表达式来删除指定索引
	// 假设我们要删除索引为2的元素 ("orange")
	indexToRemove := 2
	fruits = append(fruits[:indexToRemove], fruits[indexToRemove+1:]...)
	fmt.Println("删除索引2后的 fruits:", fruits)
	fruits = fruits[:len(fruits)-1] // 删除最后一个元素
	fmt.Println("删除最后一个元素后的 fruits:", fruits)
	fruits = fruits[1:]
	fmt.Println("删除第一个元素后的 fruits:", fruits)
	fruits = fruits[:0]
	fmt.Println("清空切片后的 fruits:", fruits)

	// ================= 4. 复制切片 =================
	// 使用 copy 函数可以避免共享底层数组带来的副作用
	src := []int{1, 2, 3}
	dst := make([]int, len(src))
	copiedCount := copy(dst, src)
	fmt.Printf("复制结果 dst: %v, 复制了 %d 个元素\n", dst, copiedCount)
	// copy不会改变原切片的长度，但会改变容量
	fmt.Printf("复制后 src: %v, 长度: %d, 容量: %d\n", src, len(src), cap(src))
	fmt.Printf("复制后 dst: %v, 长度: %d, 容量: %d\n", dst, len(dst), cap(dst))

	// ================= 5. 扩容机制观察 =================
	var dynamicSlice []int // 创建一个nil切片
	fmt.Println("\n--- 观察扩容机制 ---")
	for i := 0; i < 10; i++ {
		dynamicSlice = append(dynamicSlice, i)
		// 当len > cap时，Go会分配一个更大的底层数组，并将旧数据拷贝过去
		fmt.Printf("追加 %d -> 长度: %d, 容量: %d\n", i, len(dynamicSlice), cap(dynamicSlice))
	}

	// slices 包含一些有用的函数，如 append, copy, len, cap 等
	fmt.Println("\n--- slices 包 ---")
	src = []int{1, 2, 3}
	dst = slices.Clone(src)
	fmt.Printf("slices.Clone: %v\n", dst)
}

/*
Slice的底层原理（核心必读）
理解Slice的关键在于它的底层结构。Slice并不是直接存储数据的，它只是一个头部结构，包含三个字段：
- 指针：指向底层数组的某个位置。
- 长度：当前切片中包含的元素个数。
- 容量：从切片起始位置到底层数组末尾的元素个数。

为什么强调 slice = append(slice, item)？
当使用 append 追加元素时：
- 如果 长度 < 容量：直接在底层数组的空闲位置写入数据，切片的长度+1。此时底层数组没有改变。
- 如果 长度 == 容量（装满了）：Go会分配一个全新的、更大的底层数组，把旧数据复制过去，然后写入新数据。
此时切片指向了新数组，必须用原变量接收返回值 (slice = append(...))，否则原变量还指向旧的、装满的数组。

总结
- 创建：推荐使用 []T{} 或 make([]T, len, cap)。
- 追加：永远使用 slice = append(slice, elems...)。
- 删除：利用切片拼接 append(s[:i], s[i+1:]...)。
- 拷贝：如果需要独立修改，请使用 copy(dst, src) 创建完全独立的副本。
注意：将切片作为参数传递给函数时，函数内部对切片元素的修改会影响到外部（因为共享底层数组），但如果在函数内部发生了 append 扩容，
则外部的切片不会感知到新增的元素（除非返回并重新赋值）。
*/
