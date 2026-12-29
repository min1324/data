package graph

import (
	"fmt"
	"math"
	"sync"

	"github.com/min1324/data/heap"
	"github.com/min1324/data/queue"
	"github.com/min1324/data/stack"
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
	Weight int  // 权重值,u到v的权重,
}

func (e *Edge) Cost() int {
	if !e.b {
		return 1 // 无权重，则默认为1
	}
	return e.Weight
}

// 顶点
type Vertex struct {
	indegree  int      // 入度, u->v,则 v 的入度+1,u 的出度+1
	outdegree int      // 出度, u->v,则 u 的出度+1,v 的入度+1
	adj       sync.Map // 邻接点,可以用list表示,map[v]= edge{u,v}
}

// 添加边 u->v,如果边已存在，则不添加,返回是否添加成功
func (v *Vertex) AddEdge(e *Edge) (ok bool) {
	_, loaded := v.adj.LoadOrStore(e.Dst, e)
	return !loaded
}

// 更新边 u->v,如果边已存在，则更新,返回是否更新成功
func (v *Vertex) UpdateEdge(e *Edge) (old *Edge, loaded bool) {
	val, ok := v.adj.Load(e.Dst)
	if !ok {
		v.adj.Store(e.Dst, e)
		return e, false
	}
	old = val.(*Edge)
	v.adj.Store(e.Dst, e)
	return old, ok
}

// 判断是否邻接点，有则返回邻接的边
func (v *Vertex) HasAdj(ver int) (e *Edge, loaded bool) {
	val, ok := v.adj.Load(ver)
	if !ok {
		return nil, false
	}
	return val.(*Edge), ok
}

// 删除邻接点，返回邻接的边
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

// 获取顶点 u 的邻接点对应的边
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
	return g.getV(u).GetAdj()
}

func (g *GrapList) GetAdjEdge(u int) []*Edge {
	return g.getV(u).GetAdjEdge()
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

// 获取顶点 u 的入度
func (g *GrapList) Indegree(n int) int {
	return g.getV(n).indegree
}

// 获取顶点 u 的出度
func (g *GrapList) Outdegree(n int) int {
	return g.getV(n).outdegree
}

// BFS 广度优先搜索
// 广度优先搜索（BFS）是一种用于遍历或搜索树或图的算法。
// 它从根节点开始，沿着树的宽度遍历树的节点。
// 当访问到叶子节点时，再从叶子节点开始访问另一棵树的节点。
// 广度优先搜索通常用于寻找最短路径或最小生成树。
//
// BFS 的算法步骤如下：
// 1. 创建一个队列，将起始点入队。
// 2. 标记起始点已访问。
// 3. 当队列不为空时，从队列中取出一个顶点 u。
// 4. 遍历顶点 u 的所有邻接点 w，如果顶点 w 未被访问过，则将其标记为已访问，并将其入队。
// 5. 重复步骤 3 和 4，直到队列为空。
// BFS 的时间复杂度是 O(V+E)，其中 V 是顶点的数量，E 是边的数量。
func (g *GrapList) BFS(src int) []int {
	vlen := len(g.vertex)
	visited := make([]bool, vlen) // 记录顶点是否被访问过,避免重复访问,默认为 false
	dist := make([]int, vlen)     // 记录顶点到起始点的距离,默认为 0
	for i := range dist {
		dist[i] = math.MaxInt32 // 初始化为最大值
	}
	q := queue.NewType[int](vlen) // 创建队列
	q.Push(src)                   // 将起始点入队
	visited[src] = true           // 标记起始点已访问
	dist[src] = 0                 // 起始点到自身的距离为 0
	for !q.Empty() {
		u, ok := q.Pop()
		if !ok {
			break
		}
		vu := g.getV(u)                 // 获取顶点 u
		for _, w := range vu.GetAdj() { // 遍历顶点 u 的所有邻接点
			if visited[w] {
				continue
			}
			visited[w] = true     // 标记顶点 w 已访问
			dist[w] = dist[u] + 1 // 更新距离
			q.Push(w)             // 将顶点 w 入队
		}
	}
	return dist
}

// DFS 深度优先搜索
// 深度优先搜索（DFS）是一种用于遍历或搜索树或图的算法。
// 它从根节点开始，沿着树的深度遍历树的节点。
// 当访问到叶子节点时，再从叶子节点开始访问另一棵树的节点。
// 深度优先搜索通常用于寻找最短路径或最小生成树。
//
// DFS 的算法步骤如下：
// 1. 创建一个栈，将起始点入栈。
// 2. 标记起始点已访问。
// 3. 当栈不为空时，从栈中取出一个顶点 u。
// 4. 遍历顶点 u 的所有邻接点 w，如果顶点 w 未被访问过，则将其标记为已访问，并将其入栈。
// 5. 重复步骤 3 和 4，直到栈为空。
// DFS 的时间复杂度是 O(V+E)，其中 V 是顶点的数量，E 是边的数量。
func (g *GrapList) DFS(src int) []int {
	vlen := len(g.vertex)
	visited := make([]bool, vlen) // 记录顶点是否被访问过,避免重复访问,默认为 false
	dist := make([]int, vlen)     // 记录顶点到起始点的距离,默认为 0
	for i := range dist {
		dist[i] = math.MaxInt32 // 初始化为最大值
	}
	S := stack.NewType[int](vlen) // 创建栈
	S.Push(src)                   // 将起始点入栈
	visited[src] = true           // 标记起始点已访问
	dist[src] = 0                 // 起始点到自身的距离为 0
	for !S.Empty() {
		u, ok := S.Pop()
		if !ok {
			break
		}
		vu := g.getV(u)                 // 获取顶点 u
		for _, w := range vu.GetAdj() { // 遍历顶点 u 的所有邻接点
			if visited[w] {
				continue
			}
			visited[w] = true     // 标记顶点 w 已访问
			dist[w] = dist[u] + 1 // 更新距离
			S.Push(w)             // 将顶点 w 入栈
		}
	}
	return dist
}

// 拓扑排序,返回顶点序列
// 拓扑排序是针对有向无环图（DAG）的，它是一种线性排序，使得对于每一条有向边 (u, v)，顶点 u 在顶点 v 之前出现。
// 拓扑排序的算法有两种，Kahn 算法和 DFS 算法。
// Kahn 算法是通过入度表实现的，DFS 算法是通过邻接表实现的。
// Kahn 算法的时间复杂度是 O(V+E)，DFS 算法的时间复杂度是 O(V+E)。
func (g *GrapList) TopologicalSort() []int {
	vlen := len(g.vertex)
	var res []int
	q := queue.NewType[int](vlen)
	indegree := make([]int, vlen)
	for i := 0; i < vlen; i++ {
		id := g.Indegree(i)
		indegree[i] = id
		if id == 0 {
			q.Push(i)
		}
	}

	for !q.Empty() {
		v, ok := q.Pop()
		if !ok {
			break
		}
		res = append(res, v)
		for _, w := range g.GetAdj(v) {
			indegree[w]--
			if indegree[w] == 0 {
				q.Push(w)
			}
		}
	}
	return res
}

// Kahn 算法
// Kahn 算法是一种用于有向无环图（DAG）的拓扑排序算法。
// 它的基本思想是：从图中选择一个入度为 0 的顶点，将其输出到拓扑序列中，并将其所有邻接点的入度减 1，如果某个邻接点的入度减为 0，则将其加入队列。
// Kahn 算法的步骤如下：
// 1. 创建一个队列，将所有入度为 0 的顶点入队。
// 2. 当队列不为空时，从队列中取出一个顶点 u。
// 3. 将顶点 u 输出到拓扑序列中。
// 4. 遍历顶点 u 的所有邻接点 w，将顶点 w 的入度减 1，如果顶点 w 的入度减为 0，则将其加入队列。
// 5. 重复步骤 2 和 3，直到队列为空。
// Kahn 算法的时间复杂度是 O(V+E)，其中 V 是顶点的数量，E 是边的数量。
func (g *GrapList) Kahn() []int {
	return g.TopologicalSort()
}

// DFS 算法
// DFS 算法是一种用于有向无环图（DAG）的拓扑排序算法。
// 它的基本思想是：从图中选择一个顶点，沿着一条路径遍历，直到遇到一个已经访问过的顶点，然后回溯到上一个顶点，继续遍历。
// DFS 算法的步骤如下：
// 1. 创建一个栈，将起始点入栈。
// 2. 标记起始点已访问。
// 3. 当栈不为空时，从栈中取出一个顶点 u。
// 4. 将顶点 u 输出到拓扑序列中。
// 5. 遍历顶点 u 的所有邻接点 w，如果顶点 w 未被访问过，则将其标记为已访问，并将其入栈。
// 6. 重复步骤 3 和 4，直到栈为空。
// DFS 算法的时间复杂度是 O(V+E)，其中 V 是顶点的数量，E 是边的数量。
func (g *GrapList) DFS2() []int {
	return g.TopologicalSort()
}

// Unweighted 无权路径，找邻接点中的最短路径
func (g *GrapList) Unweighted(dst, src int) []int {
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

	q := queue.NewType[int](vlen) // 创建队列
	q.Push(src)                   // 将起始点入队
	know[src] = true              // 标记起始点已访问
	dist[src] = 0                 // 起始点到自身的距离为 0
	for !q.Empty() {
		u, ok := q.Pop()
		if !ok {
			break
		}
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

// Dijkstra 算法
// Dijkstra 算法是一种用于求解加权图中的最短路径的算法。
// 它的基本思想是：从起始点开始，每次选择距离起始点最近的顶点，将其加入最短路径中，并更新其邻接点的距离。
// Dijkstra 算法的步骤如下：
//  1. 创建一个优先队列，将起始点入队。
//  2. 从优先队列中取出距离起始点最近的顶点 u。
//  3. 将 u 标志为已访问，如果 u 是目标顶点，则算法结束。
//  4. 遍历顶点 u 的所有邻接点 w，对比通过u到达w的路径 du+C(u,w) 和当前路径 dw 权重，
//     如果 du+C(u,w) < dw ，则更新路径，将 w 入队,更新 w 的距离，记录 w 的前驱顶点为 u。
//  5. 重复步骤 3 和 4，直到队列为空。
//
// Dijkstra 算法的时间复杂度是 O(V^2)，其中 V 是顶点的数量。
func (g *GrapList) Dijkstra(dst, src int) []int {

	const unreachable = -1
	const inifity = math.MaxInt >> 1 // 防溢出

	type item struct {
		vertex int
		dist   int
	}

	vlen := len(g.vertex)
	if src < 0 || src >= vlen || dst < 0 || dst >= vlen {
		return nil
	}
	// 如果vlen很大，可以考虑使用堆或者map优化
	know := make([]bool, vlen) // 记录顶点是否被访问过,避免重复访问,默认为 false
	dist := make([]int, vlen)  // 记录顶点到起始点的距离,默认为 inifity
	path := make([]int, vlen)  // 记录顶点的前驱顶点,默认为 unreachable
	for i := 0; i < vlen; i++ {
		path[i] = unreachable
		dist[i] = inifity
	}

	hp := heap.NewType(vlen, func(i, j *item) bool {
		return i.dist < j.dist
	})
	hp.Push(&item{vertex: src, dist: 0}) // 将起始点入队

	for !hp.Empty() {
		itm, ok := hp.Pop()
		if !ok {
			break
		}
		u := itm.vertex
		know[u] = true
		if u == dst {
			break //找到目标节点，退出循环
		}
		count := 0
		for _, e := range g.GetAdjEdge(u) { // 遍历顶点 u 的所有邻接点
			w := e.Dst
			if know[w] {
				continue
			}
			// 如果通过u到达w的路径比当前路径短，则更新路径
			newDist := dist[u] + e.Cost()
			if newDist < dist[w] {
				// 对比 BFS 这里不能know[u] = true，因为 BFS 是无权路径，Dijkstra 是有权路径
				// Dijkstra 需要判断是否是最短路径，即使已经访问过，也需要判断是否是最短路径
				dist[w] = newDist                        // 更新顶点 w 到起始点的距离
				path[w] = u                              // 记录顶点 w 的前驱顶点
				hp.Push(&item{vertex: w, dist: newDist}) // 将顶点 w 入队
				count++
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

// 最大流算法
// 在有向图G=(V,E)中，求从源点s到汇点t的最大流量。
// 对于于每条边(u,v)，其容量为c(u,v)，表示从u到v的流量上限。
// 对于任意的顶点u，其入流量等于出流量，即∑v∈V c(u,v) = ∑v∈V c(v,u)。
// 增广路径：从源点s到汇点t的一条路径，路径上所有边的剩余容量都大于0。
//
// Edmonds-Karp算法：使用BFS寻找增广路径，然后使用DFS更新增广路径上的边的剩余容量。
// Ford-Fulkerson算法：使用DFS寻找增广路径，然后更新增广路径上的边的剩余容量。
// Dinic算法：使用BFS寻找增广路径，然后使用DFS更新增广路径上的边的剩余容量，使用分层图优化。
// ISAP算法：使用BFS寻找增广路径，然后使用DFS更新增广路径上的边的剩余容量，使用gap优化。
func (g *GrapList) MaxFlow(dst, src int) int {
	return 0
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
