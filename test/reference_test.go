package data_test

const (
	// MaxQueueSize max queue size
	MaxQueueSize = 1 << 30
	testCap      = 1 << 10
	testShortCap = 1 << 5
)

// use for slice
const (
	bit  = 3
	mod  = 1<<bit - 1
	null = ^uintptr(0) // -1
)

// QueueIface use in stack,queue testing
type QueueIface interface {
	Init(cap int)
	Len() int
	Push(interface{}) bool
	Pop() (interface{}, bool)
	Clean()
}

// SQInterface use in stack,queue testing
type StackIface interface {
	Init(cap int)
	Len() int
	Push(interface{}) bool
	Pop() (interface{}, bool)
	Clean()
}
