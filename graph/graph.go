package graph

import (
	"data/queue"
	"fmt"
	"math"
	"sync"

	"github.com/min1324/heap"
)

type Interface interface {
	Init(n int)            // 初始化 n 个顶点
	AddVertex(n int)       // 添加 n 个顶点
	GetAdj(u int) []int    // 获取顶点 u 的邻接点
	AddEdge(u, v int)      // 添加边 u->v
	HasEdge(u, v int) bool // 判断是否存在边 u->v
	RemoveEdge(u, v int)   // 删除边 u->v
	Clear()                // 清空
}

func newVertex() *Vertex {
	return &Vertex{}
}

func NewEdge(src, dst int, cost int) *Edge {
	return &Edge{
		Src:    src,
		Dst:    dst,
		b:      cost > 0,
		Weight: cost,
	}
}

// 边 u->v
type Edge struct {
	Src    int  // 起始点
	Dst    int  // 终止点
	b      bool // 是否有权重
	Weight int  // 权重值,u到v的权重
}

func (e *Edge) Cost() int {
	return e.Weight
}

// 顶点
type Vertex struct {
	indegree  int      // 入度, u->v,则 v 的入度+1,u 的出度+1
	outdegree int      // 出度, u->v,则 u 的出度+1,v 的入度+1
	adj       sync.Map // 邻接点,可以用list表示,map[v]= edge{u,v}
}

// 初始化顶点
func (v *Vertex) Init() {
}

// 添加边 u->v,如果边已存在，则不添加,返回是否添加成功
func (v *Vertex) AddEdge(e *Edge) (ok bool) {
	_, loaded := v.adj.LoadOrStore(e.Dst, e)
	return !loaded
}

// 判断是否存在边 u->v
func (v *Vertex) HasAdj(ver int) (e *Edge, loaded bool) {
	val, ok := v.adj.Load(ver)
	if !ok {
		return nil, false
	}
	return val.(*Edge), ok
}

// 删除边 u->v
func (v *Vertex) RemoveAdj(ver int) (e *Edge, loaded bool) {
	val, loaded := v.adj.LoadAndDelete(ver)
	if !loaded {
		return nil, false
	}
	return val.(*Edge), loaded
}

// 获取顶点 u 的邻接点
func (v *Vertex) GetAdj() []int {
	var res []int
	v.adj.Range(func(key, value any) bool {
		res = append(res, key.(int))
		return true
	})
	return res
}

// 获取顶点 u 的邻接边
func (v *Vertex) GetAdjEdge() []*Edge {
	var res []*Edge
	v.adj.Range(func(key, value any) bool {
		res = append(res, value.(*Edge))
		return true
	})
	return res
}

// 图

// 邻接表表示法，有向图
type GrapList struct {
	// TODO
	vertex []Vertex // 邻接表顶点集合，用数组表示
}

// 获取顶点 u
func (g *GrapList) getV(u int) *Vertex {
	return &g.vertex[u]
}

// 更新顶点 u,v 的入度和出度
func (g *GrapList) updateDegree(e *Edge) {
	g.getV(e.Src).outdegree++
	g.getV(e.Dst).indegree++
}

// 初始化 n 个顶点
func (g *GrapList) Init(n int) {
	g.vertex = make([]Vertex, n)
}

// 添加 n 个顶点
func (g *GrapList) AddVertex(n int) {
	for i := 0; i < n; i++ {
		g.vertex = append(g.vertex, *newVertex())
	}
}

// 获取顶点 u 的邻接点
func (g *GrapList) GetAdj(u int) []int {
	v := g.getV(u)
	return v.GetAdj()
}

func (v *GrapList) AddWeight(u, w, cost int) {
	v.AddEdge(NewEdge(u, w, cost))
}

// 添加边 u->v,如果边已存在，则不添加
func (g *GrapList) AddEdge(e *Edge) {
	ver := g.getV(e.Src)
	ok := ver.AddEdge(e)
	if ok {
		g.updateDegree(e)
	}
}

// 判断是否存在边 u->v
func (g *GrapList) HasEdge(e *Edge) bool {
	ver := g.getV(e.Src)
	_, ok := ver.HasAdj(e.Dst)
	return ok
}

// 删除边 u->v,如果是无向图，同时删除 v->u
func (g *GrapList) RemoveEdge(e *Edge) {
	ver := g.getV(e.Src)
	_, ok := ver.RemoveAdj(e.Dst)
	if ok {
		g.updateDegree(e)
	}
}

// 无权最短路径算法,按距离开始点最近的顺序输出顶点
func (g *GrapList) BFS(dst, src int) []int {
	const unreachable = -1
	vlen := len(g.vertex)
	if src < 0 || src >= vlen || dst < 0 || dst >= vlen {
		return nil
	}
	know := make([]bool, vlen) // 记录顶点是否被访问过,避免重复访问,默认为 false
	dist := make([]int, vlen)  // 记录顶点到起始点的距离,默认为 0
	path := make([]int, vlen)  // 记录顶点的前驱顶点,默认为 unreachable
	for i := range path {
		path[i] = unreachable // 初始化为 unreachable
	}

	q := queue.NewSliceQueue(vlen) // 创建队列
	q.Push(src)                    // 将起始点入队
	know[src] = true               // 标记起始点已访问
	dist[src] = 0                  // 起始点到自身的距离为 0
	for !q.Empty() {
		val, ok := q.Pop()
		if !ok {
			break
		}
		u := val.(int)
		vu := g.getV(u)                 // 获取顶点 u
		for _, w := range vu.GetAdj() { // 遍历顶点 u 的所有邻接点
			if know[w] { // 如果顶点 w 未被访问过
				continue
			}
			know[w] = true        // 标记顶点 w 已访问
			dist[w] = dist[u] + 1 // 更新距离
			path[w] = u           // 记录顶点 w 的前驱顶点
			q.Push(w)             // 将顶点 w 入队
		}
	}
	// 目标节点不可达，并且不是起始节点
	if dst != src && path[dst] == unreachable {
		return path[:0] // 返回空切片
	}
	// 构建路径
	result := make([]int, 0, len(path))
	curr := dst
	for curr != unreachable {
		result = append(result, curr)
		if curr == src {
			break
		}
		curr = path[curr]
	}
	// slices.Reverse(result) // 反转路径
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result // 返回从起始点到顶点 dst 的路径
}

// Dijkstra 算法,有权路径,按距离开始点最近的顺序输出顶点
func (g *GrapList) Dijkstra(dst, src int) []int {

	const unreachable = -1
	const inifity = math.MaxInt

	type item struct {
		vertex int
		dist   int
	}

	vlen := len(g.vertex)
	if src < 0 || src >= vlen || dst < 0 || dst >= vlen {
		return nil
	}
	know := make([]bool, vlen) // 记录顶点是否被访问过,避免重复访问,默认为 false
	dist := make([]int, vlen)  // 记录顶点到起始点的距离,默认为 inifity
	path := make([]int, vlen)  // 记录顶点的前驱顶点,默认为 unreachable
	for i := 0; i < vlen; i++ {
		path[i] = unreachable
		dist[i] = inifity
	}

	q := heap.NewType(vlen, func(i, j *item) bool {
		return i.dist < j.dist
	})
	q.Push(&item{vertex: src, dist: 0}) // 将起始点入队

	for !q.Empty() {
		itm, ok := q.Pop()
		if !ok {
			break
		}
		u := itm.vertex
		know[u] = true // 标记顶点 u 是最短路径
		if u == dst {
			break //找到目标节点，退出循环
		}
		vu := g.getV(u)                     // 获取顶点 u
		for _, e := range vu.GetAdjEdge() { // 遍历顶点 u 的所有邻接点
			w := e.Dst
			if know[w] {
				continue
			}
			// 如果通过u到达w的路径比当前路径短，则更新路径
			newDist := dist[u] + e.Cost()
			if newDist < dist[w] {
				// 对比 BFS 这里不能know[u] = true，因为 BFS 是无权路径，Dijkstra 是有权路径
				// Dijkstra 需要判断是否是最短路径，即使已经访问过，也需要判断是否是最短路径
				dist[w] = newDist                       // 更新顶点 w 到起始点的距离
				path[w] = u                             // 记录顶点 w 的前驱顶点
				q.Push(&item{vertex: w, dist: newDist}) // 将顶点 w 入队
			}
		}
	}
	// 目标节点不可达，并且不是起始节点
	if dst != src && path[dst] == unreachable {
		return path[:0] // 返回空切片
	}
	// 构建路径回溯
	result := make([]int, 0, vlen)
	curr := dst
	for curr != unreachable {
		result = append(result, curr)
		if curr == src {
			break
		}
		curr = path[curr]
	}
	// slices.Reverse(result) // 反转路径
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}
	return result // 返回从起始点到顶点 dst 的路径
}

// 以二维数组的方式输出图
func (g *GrapList) Println() {
	vlen := len(g.vertex)
	tmp := make([]int, vlen)
	for i := 0; i < vlen; i++ {
		u := g.getV(i)
		for _, e := range u.GetAdjEdge() {
			tmp[e.Dst] = 1
		}
		for j := 0; j < vlen; j++ {
			if tmp[j] == 1 {
				fmt.Printf("%d ", 1)
			} else {
				fmt.Printf("%d ", 0)
			}
		}
		fmt.Println()
	}
}

// Clear implements [Interface].
func (g *GrapList) Clear() {
	g.vertex = nil
}

// // 邻接矩阵表示法
// type GraphMatrix struct {
// 	// u->v 表示从顶点 u 到顶点 v 的边
// 	u        int      // 行，起始顶点
// 	v        int      // 列，终止顶点
// 	directed bool     // 是否有向
// 	data     [][]Edge // data[u][v] 表示从顶点 u 到顶点 v 的边
// }

// // 初始化 n 行 m 列
// func (g *GraphMatrix) Init(n int) {
// 	g.u = n
// 	g.v = n
// 	g.data = make([][]Edge, g.u)
// 	for i := 0; i < g.u; i++ {
// 		g.data[i] = make([]Edge, g.v)
// 	}
// }

// // AddVertex implements [Interface].
// func (g *GraphMatrix) AddVertex(n int) {
// 	old := g.data
// 	oldN := g.u
// 	g.Init(g.u + n)
// 	for i := 0; i < oldN; i++ {
// 		copy(g.data[i], old[i])
// 	}
// }

// // GetAdj implements [Interface].
// func (g *GraphMatrix) GetAdj(u int) []int {
// 	var result = make([]int, g.u)
// 	var j int
// 	for i := 0; i < g.u; i++ {
// 		if g.data[u][i].val == 1 {
// 			result = append(result, i)
// 			j++
// 		}
// 	}
// 	return result[:j]
// }

// // 添加边
// func (g *GraphMatrix) AddEdge(u, v int) {
// 	g.data[u][v].val = 1
// 	if !g.directed {
// 		g.data[v][u].val = 1
// 	}
// }

// func (g *GraphMatrix) HasEdge(u, v int) bool {
// 	return g.data[u][v].val == 1
// }

// func (g *GraphMatrix) RemoveEdge(u, v int) {
// 	g.data[u][v].val = 0
// 	if !g.directed {
// 		g.data[v][u].val = 0
// 	}
// }

// func (g *GraphMatrix) Size() (int, int) {
// 	return g.u, g.v
// }

// func (g *GraphMatrix) Clear() {
// 	g.data = nil
// }

// func (g *GraphMatrix) Clone() *GraphMatrix {
// 	var grap GraphMatrix
// 	grap.Init(g.u)
// 	for i := 0; i < g.u; i++ {
// 		copy(grap.data[i], g.data[i])
// 	}
// 	return &grap
// }

// // 遍历顶点 u 的所有邻接点
// func (g *GraphMatrix) Range(u int, f func(v int, val *Edge) bool) {
// 	for i := 0; i < g.u; i++ {
// 		if g.data[u][i].val == 1 {
// 			if !f(i, &g.data[u][i]) {
// 				break
// 			}
// 		}
// 	}
// }

// // Prim 算法
// func Prim(Interface) {

// }

// // Kruskal 算法
// func Kruskal() {

// }
