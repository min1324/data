package data_test

import (
	data "data/queue"
	"fmt"
	"math/rand"
	"reflect"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type mapQueue string

const (
	opEnQueue = mapQueue("EnQueue")
	opDeQueue = mapQueue("DeQueue")
)

var mapQueues = [...]mapQueue{opEnQueue, opDeQueue}

/*
1<< 20~28
1048576		20
2097152		21
4194304		22
8388608		23
16777216	24
33554432	25
67108864	26
134217728	27
268435456	28
*/
const queueMaxSize = 1 << 24    // queue max size
const prevEnQueueSize = 1 << 20 // queue previous EnQueue

type bench struct {
	setup func(*testing.B, QueueIface)
	perG  func(b *testing.B, pb *testing.PB, i int, m QueueIface)
}

func benchMap(b *testing.B, bench bench) {
	for _, m := range [...]QueueIface{
		// queue
		&data.Queue{},

		// // stack
		// &MutexStack{},
		// &stack.Stack{},
	} {
		b.Run(fmt.Sprintf("%T", m), func(b *testing.B) {
			m = reflect.New(reflect.TypeOf(m).Elem()).Interface().(QueueIface)
			m.Init(testCap)
			// if q, ok := m.(*queue.LRQueue); ok {
			// 	q.InitWith(queueMaxSize)
			// }
			// if q, ok := m.(*queue.DRQueue); ok {
			// 	q.InitWith(queueMaxSize)
			// }
			// if q, ok := m.(*queue.SRQueue); ok {
			// 	q.InitWith(queueMaxSize)
			// }

			// setup
			if bench.setup != nil {
				bench.setup(b, m)
			}

			b.ResetTimer()

			var i int64
			b.RunParallel(func(pb *testing.PB) {
				id := int(atomic.AddInt64(&i, 1) - 1)
				bench.perG(b, pb, (id * b.N), m)
			})
			// free
			m.Init(testCap)
		})
	}
}

func BenchmarkEnQueue(b *testing.B) {
	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				m.Push(i)
			}
		},
	})
}

func BenchmarkDeQueue(b *testing.B) {
	// 由于预存的数量<出队数量，无法准确测试dequeue
	const prevsize = 1 << 20
	benchMap(b, bench{
		setup: func(b *testing.B, m QueueIface) {
			for i := 0; i < prevsize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				m.Pop()
			}
		},
	})
}

func BenchmarkMostlyEnQueue(b *testing.B) {
	const bit = 4
	const mark = 1<<bit - 1
	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
			for i := 0; i < prevEnQueueSize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				if mark == 0 {
					m.Pop()
				} else {
					m.Push(i)
				}
			}
		},
	})
}

func BenchmarkMostlyDeQueue(b *testing.B) {
	const bit = 4
	const mark = 1<<bit - 1
	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
			for i := 0; i < prevEnQueueSize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				if i&mark == 0 {
					m.Push(i)
				} else {
					m.Pop()
				}
			}
		},
	})
}

func BenchmarkBalance(b *testing.B) {

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
			for i := 0; i < prevEnQueueSize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				m.Push(i)
				m.Pop()
			}
		},
	})
}

func BenchmarkCollision(b *testing.B) {

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
			for i := 0; i < prevEnQueueSize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			for ; pb.Next(); i++ {
				if i&1 == 0 {
					m.Push(i)
				} else {
					m.Pop()
				}
			}
		},
	})
}

func BenchmarkInterlace(b *testing.B) {

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
			for i := 0; i < prevEnQueueSize; i++ {
				m.Push(i)
			}
		},

		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			j := 0
			for ; pb.Next(); i++ {
				j += (i & 1)
				if j&1 == 0 {
					m.Push(i)
				} else {
					m.Pop()
				}
			}
		},
	})
}

func BenchmarkConcurrentDeQueue(b *testing.B) {

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
		},
		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			var wg sync.WaitGroup
			exit := make(chan struct{}, 1)
			defer func() {
				close(exit)
				wg.Wait()
				exit = nil
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-exit:
						return
					default:
						m.Push(1)
					}
				}
			}()
			for ; pb.Next(); i++ {
				m.Pop()
			}
		},
	})
}

func BenchmarkConcurrentEnQueue(b *testing.B) {

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {
		},
		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			var wg sync.WaitGroup
			exit := make(chan struct{}, 1)
			defer func() {
				close(exit)
				wg.Wait()
				exit = nil
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-exit:
						return
					default:
						m.Pop()
					}
				}
			}()
			for ; pb.Next(); i++ {
				m.Push(1)
			}
		},
	})
}

func BenchmarkConcurrentRand(b *testing.B) {
	rand.Seed(time.Now().Unix())

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {

		},
		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			var wg sync.WaitGroup
			exit := make(chan struct{}, 1)
			var j uint64
			defer func() {
				close(exit)
				wg.Wait()
				exit = nil
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-exit:
						return
					default:
						if (j^9)&1 == 0 {
							m.Push(j)
						} else {
							m.Pop()
						}
						atomic.AddUint64(&j, 1)
					}
				}
			}()
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					select {
					case <-exit:
						return
					default:
						if (j^2)&1 == 0 {
							m.Push(j)
						} else {
							m.Pop()
						}
						atomic.AddUint64(&j, 1)
					}
				}
			}()
			for ; pb.Next(); i++ {
				if (j^3)&1 == 0 {
					m.Push(j)
				} else {
					m.Pop()
				}
				atomic.AddUint64(&j, 1)
			}
		},
	})
}

func BenchmarkConcurrentMulRand(b *testing.B) {
	rand.Seed(time.Now().Unix())

	const size = 1 << 10
	const mod = size - 1
	var random [size]int

	for i := range random {
		random[i] = rand.Intn(10) & 1
	}

	benchMap(b, bench{
		setup: func(_ *testing.B, m QueueIface) {

		},
		perG: func(b *testing.B, pb *testing.PB, i int, m QueueIface) {
			exit := make(chan struct{}, 1)
			var wg sync.WaitGroup
			defer func() {
				close(exit)
				wg.Wait()
				exit = nil
			}()
			for g := int64(runtime.GOMAXPROCS(0)); g > 1; g-- {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var j uint64
					for {
						select {
						case <-exit:
							return
						default:
							if random[atomic.AddUint64(&j, 1)&mod] == 0 {
								m.Push(j)
							} else {
								m.Pop()
							}
						}
					}
				}()
			}
			for ; pb.Next(); i++ {
				if random[i&mod] == 0 {
					m.Push(i)
				} else {
					m.Pop()
				}
			}
		},
	})
}
