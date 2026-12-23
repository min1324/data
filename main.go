package main

// 文件名可以保存为 main.go

// 导入标准库
import (
	"fmt"
)

// 声明常量
const Pi = 3.14159

// main函数是程序的入口
func main() {
	// 1. 变量声明与赋值
	var name string = "Hello" // 显式指定类型并赋值
	var age = 5               // 自动推断类型
	var isAwesome bool        // 只声明不赋值，默认为零值 (bool的零值是false)
	city := "Beijing"         // := 短变量声明 (只能在函数内部使用)

	fmt.Println("名字:", name)
	fmt.Println("年龄:", age)
	fmt.Println("是否优秀:", isAwesome)
	fmt.Println("城市:", city)

	// 2. 基本数据类型
	var integer int = 100
	var floatNum float64 = 20.5
	fmt.Printf("整数: %d, 浮点数: %f\n", integer, floatNum)

	// 3. 控制流：if-else
	if age >= 18 {
		fmt.Println(name, "已成年")
	} else {
		fmt.Println(name, "未成年")
	}

	// 4. 控制流：for循环 (Go没有while关键字，用for代替)
	sum := 0
	for i := 1; i <= 5; i++ {
		sum += i
	}
	fmt.Println("1到5的累加和是:", sum)

	// 5. 调用自定义函数
	result := add(10, 20)
	fmt.Println("10 + 20 =", result)

	// 6. 数组与切片
	var arr [3]int = [3]int{1, 2, 3}       // 固定长度数组
	slice := []string{"Go", "Python", "C"} // 动态长度切片
	fmt.Println("数组:", arr)
	fmt.Println("切片:", slice)

	// 7. 遍历切片
	for index, value := range slice {
		fmt.Printf("索引: %d, 值: %s\n", index, value)
	}
	for i := 0; i < len(slice); i++ {
		fmt.Printf("索引: %d, 值: %s\n", i, slice[i])
	}
}

// 自定义函数：接收两个int参数，返回它们的和
func add(a int, b int) int {
	return a + b
}

// ================= 1. 包级别的变量声明 =================
// 1.1 使用 var 关键字，显式指定类型。如果没有赋值，使用零值
var globalName string // 零值为 ""

// 1.2 显式指定类型并赋值
var globalVersion float64 = 1.14

// 1.3 类型推断（省略类型）
var globalAuthor = "CodeGeeX"

// ================= 2. 自定义类型与类型别名 =================
// 2.1 基于基础类型创建新的自定义类型
// MyInt 拥有 int 的底层结构，但它们是不同的类型，不能直接互相赋值
type MyInt int

// 2.2 结构体声明 - Go语言中用于面向对象/聚合数据的基础
type User struct {
	Name string
	Age  int
}

// ================= 3. 函数与接口声明 =================
// 3.1 声明一个函数 (参数名在前，类型在后；返回类型在最后)
func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

// 3.2 声明一个接口
type Speaker interface {
	Speak() string
}

// 让 User 实现 Speaker 接口
func (u User) Speak() string {
	return "Hello, I am " + u.Name
}

func otherFunc() {
	// ================= 4. 函数内部的变量声明 =================
	// 4.1 使用 var 声明
	var x int = 10
	var y = 20 // 类型推断
	var z int  // 只声明，默认零值 0
	fmt.Printf("x: %d, y: %d, z: %d\n", x, y, z)

	// 4.2 使用 := 短变量声明 (只能在函数内部使用，最常用！)
	city := "Beijing"
	fmt.Println("City:", city)

	// 4.3 多变量同时声明
	var a, b, c = 1, 2.5, "Go"
	d, e, f := true, false, "!"
	fmt.Printf("a:%d, b:%f, c:%s, d:%t, e:%t, f:%s\n", a, b, c, d, e, f)

	// ================= 5. 常量声明 =================
	// 使用 const 关键字，声明时必须赋值，且后续不可更改
	const Pi = 3.14159
	const URL string = "https://codegeex.cn"
	fmt.Printf("Pi: %f, URL: %s\n", Pi, URL)

	// ================= 6. 使用自定义类型 =================
	// 6.1 使用 MyInt
	var myAge MyInt = 18
	// myAge = 20 // 错误：cannot use 20 (untyped int constant) as MyInt value
	myAge = MyInt(20) // 需要显式类型转换
	fmt.Println("MyAge:", myAge)

	// 6.2 使用结构体
	user := User{
		Name: "Alice",
		Age:  25,
	}
	fmt.Println("User:", user)

	// 6.3 使用接口
	var s Speaker = user
	fmt.Println(s.Speak())
}
