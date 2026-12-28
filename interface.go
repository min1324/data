package data

// 基础接口定义，用于数据结构的抽象
// 对队列，栈，堆等数据结构进行抽象
type Base interface {
	Cap() int
	Len() int
	Empty() bool
	Full() bool
	Push(val any) bool
	Pop() (val any, ok bool)
}
