package graph

import (
	"container/heap"
	"math"
)

type edge struct {
	To     int
	Weight int
}

type heapItem struct {
	Node     int
	Priority int
}

type Heap []heapItem

func (h Heap) Len() int           { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i].Priority < h[j].Priority }
func (h Heap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }

func (h *Heap) Push(x any) {
	*h = append(*h, x.(heapItem))
}

func (h *Heap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

type graph map[int][]edge

func buildGraph(edges [][]int, directed bool) graph {
	graph := map[int][]edge{}
	for _, e := range edges {
		from, to, dist := e[0], e[1], e[2]
		graph[from] = append(graph[from], edge{
			To:     to,
			Weight: dist,
		})

		if !directed {
			graph[to] = append(graph[to], edge{
				To:     from,
				Weight: dist,
			})
		}
	}
	return graph
}

// Dijkstra returns shortest distances from src.
// Return -1 for unreachable vertices.
// All edge weights are non-negative.
// Target: O((V+E) log V)
func Dijkstra(n int, edges [][]int, src int) []int {
	graph := buildGraph(edges, false)

	h := &Heap{heapItem{Node: src, Priority: 0}}
	heap.Init(h)

	distances := make([]int, n)
	for i := range distances {
		distances[i] = math.MaxInt
	}
	distances[src] = 0

	visited := make([]bool, n)
	for h.Len() > 0 {
		node := heap.Pop(h).(heapItem)
		if visited[node.Node] {
			continue
		}
		visited[node.Node] = true

		edges := graph[node.Node]
		for _, edge := range edges {
			dist := node.Priority + edge.Weight
			if dist < distances[edge.To] {
				distances[edge.To] = dist
				heap.Push(h, heapItem{Node: edge.To, Priority: dist})
			}
		}
	}

	for i, dist := range distances {
		if dist == math.MaxInt {
			distances[i] = -1
		}
	}

	return distances
}

// BellmanFord returns shortest distances from src in a directed graph.
// Each edge is {from, to, weight}; negative edge weights are allowed.
// Return math.MaxInt for unreachable vertices (finite distances must be smaller).
// ok is false if a negative-weight cycle is reachable from src;
// in that case, the returned distances are unspecified.
// Assume n >= 1, src and edge endpoints are in [0, n), and sums fit in int.
// Target: O(VE)
func BellmanFord(n int, edges [][]int, src int) (dist []int, ok bool) {
	graph := buildGraph(edges, true)

	dist = make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt
	}
	dist[src] = 0

	ok = true
	for i := range n {
		prevRoundDists := append([]int{}, dist...)
		for from := range n {
			if prevRoundDists[from] == math.MaxInt {
				continue
			}

			for _, edge := range graph[from] {
				newRoundDist := prevRoundDists[from] + edge.Weight
				if newRoundDist < dist[edge.To] {
					dist[edge.To] = newRoundDist
					if i == n-1 {
						ok = false
					}
				}
			}
		}
	}
	return
}

// Prim returns the MST total weight.
// ok is false if the graph is disconnected.
// Negative edge weights are allowed.
// Target: O((V+E) log V)
func Prim(n int, edges [][]int) (total int, ok bool) {
	panic("TODO")
}

// Kruskal returns the MST total weight.
// ok is false if the graph is disconnected.
// Negative edge weights are allowed.
// Target: O(E log E)
func Kruskal(n int, edges [][]int) (total int, ok bool) {
	panic("TODO")
}
