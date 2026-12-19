package data

import "github.com/min1324/sets"

type Interface interface {
	Init(cap uint64)
	Cap() int
	Len() int
	Empty() bool
	Add(val uint64) bool
	Has(val uint64) bool
	Remove(val uint64) (loaded bool)
	Min() (val uint64, loaded bool)
	Max() (val uint64, loaded bool)
	TakeMin() (val uint64, loaded bool)
	TakeMax() (val uint64, loaded bool)
}

type Sets struct {
	sets.Scope[uint64]
}

func New(cap int) Interface {
	var s Sets
	s.Init(uint64(cap))
	return &s
}
