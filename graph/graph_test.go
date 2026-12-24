package graph_test

import (
	"data/graph"
	"slices"
	"testing"
)

/*
测试用例图：
列\行
0 0 1 2 3 4 5 6 7
0 0 0 0 0 0 0 0 0
1 0 0 1 0 1 0 0 0
2 0 0 0 0 1 0 0 0
3 0 1 0 0 0 0 1 0
4 0 0 0 1 0 1 0 1
5 0 0 0 0 0 0 0 1
6 0 0 0 0 0 0 0 0
7 0 0 0 0 0 0 1 0
*/
var vertexNum = 8
var edgeSlice []graph.Edge = []graph.Edge{
	{Src: 1, Dst: 2, Weight: 2},  // 1->2
	{Src: 1, Dst: 4, Weight: 1},  // 1->4
	{Src: 2, Dst: 4, Weight: 3},  // 2->4
	{Src: 2, Dst: 5, Weight: 10}, // 2->5
	{Src: 3, Dst: 1, Weight: 4},  // 3->1
	{Src: 3, Dst: 6, Weight: 5},  // 3->6
	{Src: 4, Dst: 3, Weight: 2},  // 4->3
	{Src: 4, Dst: 5, Weight: 2},  // 4->5
	{Src: 4, Dst: 6, Weight: 8},  // 4->8
	{Src: 4, Dst: 7, Weight: 4},  // 4->7
	{Src: 5, Dst: 7, Weight: 6},  // 5->7
	{Src: 7, Dst: 6, Weight: 1},  // 7->6
}

func TestGrapList_OptEdge(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		edge *graph.Edge
		want bool
	}{
		// TODO: Add test cases.
		{"0,0", &graph.Edge{Src: 0, Dst: 0}, false},
		{"1,2", &graph.Edge{Src: 1, Dst: 2}, true},
		{"1,3", &graph.Edge{Src: 1, Dst: 3}, false},
		{"1,4", &graph.Edge{Src: 1, Dst: 4}, true},
		{"2,4", &graph.Edge{Src: 2, Dst: 4}, true},
		{"3,1", &graph.Edge{Src: 3, Dst: 1}, true},
		{"3,6", &graph.Edge{Src: 3, Dst: 6}, true},
		{"4,3", &graph.Edge{Src: 4, Dst: 3}, true},
		{"4,5", &graph.Edge{Src: 4, Dst: 5}, true},
		{"5,7", &graph.Edge{Src: 5, Dst: 7}, true},
		{"7,6", &graph.Edge{Src: 7, Dst: 6}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var g graph.GrapList
			g.Init(vertexNum)
			for _, v := range edgeSlice {
				g.AddEdge(&v)
			}
			got := g.HasEdge(tt.edge)
			if got != tt.want {
				t.Errorf("HasEdge(%v) = %v, want %v", tt.edge, got, tt.want)
			}
			g.RemoveEdge(tt.edge)
			if got = g.HasEdge(tt.edge); got {
				t.Errorf("after RemoveEdge,HasEdge(%v) = %v, want false", tt.edge, got)
			}
		})
	}
}

func TestGrapList_GetAdj(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		u    int
		want []int
	}{
		// TODO: Add test cases.
		{"0", 0, []int{}},
		{"1", 1, []int{2, 4}},
		{"2", 2, []int{4, 5}},
		{"3", 3, []int{1, 6}},
		{"4", 4, []int{3, 5, 6, 7}},
		{"5", 5, []int{7}},
		{"6", 6, []int{}},
		{"7", 7, []int{6}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var g graph.GrapList
			g.Init(vertexNum)
			for _, v := range edgeSlice {
				g.AddEdge(&v)
			}
			got := g.GetAdj(tt.u)
			slices.Sort(got)
			// TODO: update the condition below to compare got with tt.want.
			if len(got) != len(tt.want) {
				t.Errorf("GetAdj(len) = %v, want %v", got, tt.want)
			}
			t.Logf("got:%v,want:%v", got, tt.want)
			for i := 0; i < len(got); i++ {
				if got[i] != tt.want[i] {
					t.Errorf("GetAdj() = %v, want %v", got[i], tt.want[i])
				}
			}
		})
	}
}

func TestGrapList_BFS(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		src  int
		dst  int
		want []int
	}{
		// TODO: Add test cases.
		{"0->0", 0, 0, []int{0}},
		{"1->2", 1, 2, []int{1, 2}},
		{"1->3", 1, 3, []int{1, 4, 3}},
		{"1->4", 1, 4, []int{1, 4}},
		// {"1->5", 1, 5, []int{1, 2, 5}}, // []int{1, 4, 5} 都行
		{"1->7", 1, 7, []int{1, 4, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var g graph.GrapList
			g.Init(vertexNum)
			for _, v := range edgeSlice {
				g.AddEdge(&v)
			}
			got := g.BFS(tt.dst, tt.src)
			// TODO: update the condition below to compare got with tt.want.
			if len(got) != len(tt.want) {
				t.Errorf("BFS len(%v->%v) = %v, want %v", tt.src, tt.dst, got, tt.want)
			}
			t.Logf("got:%v,want:%v", got, tt.want)
			for i := 0; i < len(got); i++ {
				if got[i] != tt.want[i] {
					t.Errorf("BFS(%v->%v) = %v, want %v", tt.src, tt.dst, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestGrapList_Dijkstra(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		src  int
		dst  int
		want []int
	}{
		// TODO: Add test cases.
		{"0->0", 0, 0, []int{0}},
		{"1->2", 1, 2, []int{1, 2}},
		{"1->3", 1, 3, []int{1, 4, 3}},
		{"1->4", 1, 4, []int{1, 4}},
		{"1->5", 1, 5, []int{1, 4, 5}},
		{"1->6", 1, 6, []int{1, 4, 7, 6}},
		{"1->7", 1, 7, []int{1, 4, 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var g graph.GrapList
			g.Init(vertexNum)
			for _, v := range edgeSlice {
				g.AddEdge(&v)
			}
			got := g.Dijkstra(tt.dst, tt.src)
			// TODO: update the condition below to compare got with tt.want.
			if len(got) != len(tt.want) {
				t.Errorf("Dijkstra len(%v->%v) = %v, want %v", tt.src, tt.dst, got, tt.want)
			}
			t.Logf("got:%v,want:%v", got, tt.want)
			for i := 0; i < len(got); i++ {
				if got[i] != tt.want[i] {
					t.Errorf("Dijkstra(%v->%v) = %v, want %v", tt.src, tt.dst, got[i], tt.want[i])
				}
			}
		})
	}
}
