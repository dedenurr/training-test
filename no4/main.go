package main

import (
	"fmt"
	"sort"
)

// Edge struct
type Edge struct {
	u, v   int
	weight int
}

// Union-Find (Disjoint Set)
type UnionFind struct {
	parent []int
	rank   []int
}

func NewUnionFind(n int) *UnionFind {
	p := make([]int, n+1)
	r := make([]int, n+1)
	for i := 1; i <= n; i++ {
		p[i] = i
	}
	return &UnionFind{parent: p, rank: r}
}

func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x])
	}
	return uf.parent[x]
}

func (uf *UnionFind) Union(a, b int) bool {
	rootA := uf.Find(a)
	rootB := uf.Find(b)
	if rootA == rootB {
		return false
	}
	if uf.rank[rootA] < uf.rank[rootB] {
		uf.parent[rootA] = rootB
	} else if uf.rank[rootA] > uf.rank[rootB] {
		uf.parent[rootB] = rootA
	} else {
		uf.parent[rootB] = rootA
		uf.rank[rootA]++
	}
	return true
}

// Build MST using Kruskal
func buildMST(n int, edges []Edge) map[int][]Edge {
	sort.Slice(edges, func(i, j int) bool {
		return edges[i].weight < edges[j].weight
	})

	uf := NewUnionFind(n)
	mst := make(map[int][]Edge)

	for _, e := range edges {
		if uf.Union(e.u, e.v) {
			// undirected graph
			mst[e.u] = append(mst[e.u], Edge{e.u, e.v, e.weight})
            mst[e.v] = append(mst[e.v], Edge{e.v, e.u, e.weight})
		}
	}

	return mst
}

// DFS to find path cost in MST
func dfs(curr, dest int, visited map[int]bool, mst map[int][]Edge) (bool, int) {
	if curr == dest {
		return true, 0
	}

	visited[curr] = true

	for _, e := range mst[curr] {
		if !visited[e.v] {
			found, cost := dfs(e.v, dest, visited, mst)
			if found {
				return true, cost + e.weight
			}
		}
	}

	return false, 0
}

// Final function required by the problem
func getMinimumCostMST(graph_nodes int, graph_from, graph_to, graph_weight []int, source, destination int) int {
	var edges []Edge
	for i := range graph_from {
		edges = append(edges, Edge{
			u:      graph_from[i],
			v:      graph_to[i],
			weight: graph_weight[i],
		})
	}

	// Step 1: Build MST
	mst := buildMST(graph_nodes, edges)

	// Step 2: Find path cost in MST using DFS
	visited := make(map[int]bool)
	found, cost := dfs(source, destination, visited, mst)

	if !found {
		return -1
	}

	return cost
}

func main() {
	// Sample provided in problem statement
	graph_nodes := 3

	graph_from := []int{1, 2, 1}
	graph_to := []int{2, 3, 3}
	graph_weight := []int{5, 3, 4}

	source := 1
	destination := 3

	result := getMinimumCostMST(graph_nodes, graph_from, graph_to, graph_weight, source, destination)

	fmt.Println("Minimum MST path cost:", result)
}
