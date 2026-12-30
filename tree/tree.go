package tree

type Tree interface {
	Insert(val any)
	Delete(val any)
	Find(val any) bool
	FindMin() (val any, ok bool)
	FindMax() (val any, ok bool)
	Walk(fn func(val any) bool)
	Init(fn func(a, b any) int)
}
