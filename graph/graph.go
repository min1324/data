package graph

import (
	"container/list"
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

// 图

type entry struct {
	val int
}

// 邻接矩阵表示法
type GraphMatrix struct {
	// u->v 表示从顶点 u 到顶点 v 的边
	u    int  // 行，起始顶点
	v    int  // 列，终止顶点
	flag bool // 是否有向
	data [][]entry
}

// 初始化 n 行 m 列
func (g *GraphMatrix) Init(n int) {
	g.u = n
	g.v = n
	g.data = make([][]entry, g.u)
	for i := 0; i < g.u; i++ {
		g.data[i] = make([]entry, g.v)
	}
}

// AddVertex implements [Interface].
func (g *GraphMatrix) AddVertex(n int) {
	old := g.data
	oldN := g.u
	g.Init(g.u + n)
	for i := 0; i < oldN; i++ {
		copy(g.data[i], old[i])
	}
}

// GetAdj implements [Interface].
func (g *GraphMatrix) GetAdj(u int) []int {
	var result = make([]int, g.u)
	var j int
	for i := 0; i < g.u; i++ {
		if g.data[u][i].val == 1 {
			result = append(result, i)
			j++
		}
	}
	return result[:j]
}

// 添加边
func (g *GraphMatrix) AddEdge(u, v int) {
	g.data[u][v].val = 1
	if !g.flag {
		g.data[v][u].val = 1
	}
}

func (g *GraphMatrix) HasEdge(u, v int) bool {
	return g.data[u][v].val == 1
}

func (g *GraphMatrix) RemoveEdge(u, v int) {
	g.data[u][v].val = 0
	if !g.flag {
		g.data[v][u].val = 0
	}
}

func (g *GraphMatrix) Size() (int, int) {
	return g.u, g.v
}

func (g *GraphMatrix) Clear() {
	g.data = nil
}

func (g *GraphMatrix) Clone() *GraphMatrix {
	var grap GraphMatrix
	grap.Init(g.u)
	for i := 0; i < g.u; i++ {
		copy(grap.data[i], g.data[i])
	}
	return &grap
}

// 遍历顶点 u 的所有邻接点
func (g *GraphMatrix) Range(u int, f func(v int, val *entry) bool) {
	for i := 0; i < g.u; i++ {
		if g.data[u][i].val == 1 {
			if !f(i, &g.data[u][i]) {
				break
			}
		}
	}
}

// Prim 算法
func Prim(Interface) {

}

// Kruskal 算法
func Kruskal() {

}

// 邻接表表示法,采用双向链表
type GrapList struct {
	// TODO
	flag   bool         // 是否有向,默认有向
	vertex []*list.List // 邻接表顶点集合，用数组表示,元素可以使用map代替
}

type node struct {
	u   int // 行
	v   int // 列
	val any // 权重值
}

// 初始化 n 个顶点
func (g *GrapList) Init(n int) {
	g.vertex = make([]*list.List, n)
	for _, v := range g.vertex {
		v.Init()
	}
}

// 添加 n 个顶点
func (g *GrapList) AddVertex(n int) {
	for i := 0; i < n; i++ {
		g.vertex = append(g.vertex, list.New())
	}
}

// 获取顶点 u 的邻接点
func (g *GrapList) GetAdj(u int) []int {
	l := g.vertex[u]
	var res []int
	for e := l.Front(); e != nil; e = e.Next() {
		res = append(res, e.Value.(*node).v)
	}
	return res
}

// 添加边 u->v,如果是无向图，同时添加 v->u,如果边已存在，则不添加
func (g *GrapList) AddEdge(u, v int) {
	l := g.vertex[u]
	for e := l.Front(); e != nil; e = e.Next() {
		if e.Value.(*node).v == v {
			return
		}
	}
	l.PushBack(&node{u: u, v: v})
	if g.flag {
		g.vertex[v].PushBack(&node{u: v, v: u})
	}
}

// 判断是否存在边 u->v
func (g *GrapList) HasEdge(u, v int) bool {
	l := g.vertex[u]
	for e := l.Front(); e != nil; e = e.Next() {
		if e.Value.(*node).v == v {
			return true
		}
	}
	return false
}

// 删除边 u->v,如果是无向图，同时删除 v->u
func (g *GrapList) RemoveEdge(u, v int) {
	l := g.vertex[u]
	for e := l.Front(); e != nil; e = e.Next() {
		if e.Value.(*node).v == v {
			l.Remove(e)
			if g.flag {
				g.vertex[v].Remove(e)
			}
			break
		}
	}
}

// Clear implements [Interface].
func (g *GrapList) Clear() {
	g.vertex = nil
}
