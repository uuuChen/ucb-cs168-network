package graph

import (
	"math"
	"reflect"
	"testing"
)

func TestDijkstra(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][]int
		src   int
		want  []int
	}{
		{
			name: "basic",
			n:    5,
			edges: [][]int{
				{0, 1, 10},
				{1, 2, 10},
				{0, 2, 15},
				{2, 3, 3},
				{3, 4, 4},
				{0, 4, 30},
				{1, 4, 20},
			},
			src:  0,
			want: []int{0, 10, 15, 18, 22},
		},
		{
			name: "distance improvement",
			n:    4,
			edges: [][]int{
				{0, 1, 10},
				{0, 2, 1},
				{2, 1, 2},
				{1, 3, 4},
			},
			src:  0,
			want: []int{0, 3, 1, 7},
		},
		{
			name: "disconnected",
			n:    4,
			edges: [][]int{
				{0, 1, 5},
			},
			src:  0,
			want: []int{0, 5, -1, -1},
		},
		{
			name: "zero weight",
			n:    3,
			edges: [][]int{
				{0, 1, 0},
				{1, 2, 0},
				{0, 2, 5},
			},
			src:  0,
			want: []int{0, 0, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Dijkstra(tt.n, tt.edges, tt.src)
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBellmanFord(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][]int
		src   int
		want  []int
		ok    bool
	}{
		{
			name: "basic",
			n:    5,
			edges: [][]int{
				{0, 1, 10},
				{1, 2, 10},
				{0, 2, 15},
				{2, 3, 3},
				{3, 4, 4},
				{0, 4, 30},
				{1, 4, 20},
			},
			src:  0,
			want: []int{0, 10, 15, 18, 22},
			ok:   true,
		},
		{
			name: "negative edges without negative cycle",
			n:    5,
			edges: [][]int{
				{0, 1, 6},
				{0, 2, 7},
				{1, 2, 8},
				{1, 3, 5},
				{1, 4, -4},
				{2, 3, -3},
				{2, 4, 9},
				{3, 1, -2},
				{4, 0, 2},
				{4, 3, 7},
			},
			src:  0,
			want: []int{0, 2, 7, 4, -2},
			ok:   true,
		},
		{
			name: "negative one is a valid distance",
			n:    4,
			edges: [][]int{
				{0, 1, -1},
				{1, 2, -2},
			},
			src:  0,
			want: []int{0, -1, -3, math.MaxInt},
			ok:   true,
		},
		{
			name: "directed edges and nonzero source",
			n:    4,
			edges: [][]int{
				{0, 2, 1},
				{2, 1, -2},
				{1, 3, 5},
			},
			src:  2,
			want: []int{math.MaxInt, -2, 0, 3},
			ok:   true,
		},
		{
			name: "requires all relaxation rounds",
			n:    5,
			edges: [][]int{
				{3, 4, -1},
				{2, 3, -1},
				{1, 2, -1},
				{0, 1, -1},
			},
			src:  0,
			want: []int{0, -1, -2, -3, -4},
			ok:   true,
		},
		{
			name: "zero weight cycle",
			n:    4,
			edges: [][]int{
				{0, 1, 2},
				{1, 2, -2},
				{2, 1, 2},
				{2, 3, 0},
			},
			src:  0,
			want: []int{0, 2, 0, 0},
			ok:   true,
		},
		{
			name: "parallel edges",
			n:    3,
			edges: [][]int{
				{0, 1, -2},
				{0, 1, 5},
				{1, 2, 3},
				{0, 2, 10},
			},
			src:  0,
			want: []int{0, -2, 1},
			ok:   true,
		},
		{
			name: "no edges",
			n:    3,
			src:  1,
			want: []int{math.MaxInt, 0, math.MaxInt},
			ok:   true,
		},
		{
			name: "single vertex",
			n:    1,
			src:  0,
			want: []int{0},
			ok:   true,
		},
		{
			name: "nonnegative self loops",
			n:    2,
			edges: [][]int{
				{0, 0, 0},
				{0, 1, 3},
				{1, 1, 2},
			},
			src:  0,
			want: []int{0, 3},
			ok:   true,
		},
		{
			name: "unreachable negative edge",
			n:    4,
			edges: [][]int{
				{0, 1, 2},
				{2, 3, -5},
			},
			src:  0,
			want: []int{0, 2, math.MaxInt, math.MaxInt},
			ok:   true,
		},
		{
			name: "unreachable negative cycle",
			n:    4,
			edges: [][]int{
				{0, 1, 2},
				{2, 3, -2},
				{3, 2, 1},
				{3, 0, 1},
			},
			src:  0,
			want: []int{0, 2, math.MaxInt, math.MaxInt},
			ok:   true,
		},
		{
			name: "reachable negative cycle away from source",
			n:    4,
			edges: [][]int{
				{0, 1, 1},
				{1, 2, -2},
				{2, 1, 1},
				{2, 3, 4},
			},
			src: 0,
			ok:  false,
		},
		{
			name: "negative cycle through source",
			n:    2,
			edges: [][]int{
				{0, 1, 2},
				{1, 0, -3},
			},
			src: 0,
			ok:  false,
		},
		{
			name: "single vertex negative self loop",
			n:    1,
			edges: [][]int{
				{0, 0, -1},
			},
			src: 0,
			ok:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := BellmanFord(tt.n, tt.edges, tt.src)
			if ok != tt.ok {
				t.Fatalf("ok=%v, want %v", ok, tt.ok)
			}
			if ok && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFloydWarshall(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][]int
		want  [][]int
		ok    bool
	}{
		{
			name: "basic directed graph",
			n:    5,
			edges: [][]int{
				{0, 1, 10},
				{1, 2, 10},
				{0, 2, 15},
				{2, 3, 3},
				{3, 4, 4},
				{0, 4, 30},
				{1, 4, 20},
			},
			want: [][]int{
				{0, 10, 15, 18, 22},
				{math.MaxInt, 0, 10, 13, 17},
				{math.MaxInt, math.MaxInt, 0, 3, 7},
				{math.MaxInt, math.MaxInt, math.MaxInt, 0, 4},
				{math.MaxInt, math.MaxInt, math.MaxInt, math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "multiple intermediate vertices",
			n:    4,
			edges: [][]int{
				{0, 3, 2},
				{3, 2, 3},
				{2, 1, 4},
				{0, 1, 20},
			},
			want: [][]int{
				{0, 9, 5, 2},
				{math.MaxInt, 0, math.MaxInt, math.MaxInt},
				{math.MaxInt, 4, 0, math.MaxInt},
				{math.MaxInt, 7, 3, 0},
			},
			ok: true,
		},
		{
			name: "negative edges without negative cycle",
			n:    4,
			edges: [][]int{
				{0, 1, 4},
				{0, 2, 5},
				{1, 2, -6},
				{2, 3, 1},
				{3, 1, 7},
			},
			want: [][]int{
				{0, 4, -2, -1},
				{math.MaxInt, 0, -6, -5},
				{math.MaxInt, 8, 0, 1},
				{math.MaxInt, 7, 1, 0},
			},
			ok: true,
		},
		{
			name: "disconnected with negative edge",
			n:    4,
			edges: [][]int{
				{0, 1, 2},
				{2, 3, -5},
			},
			want: [][]int{
				{0, 2, math.MaxInt, math.MaxInt},
				{math.MaxInt, 0, math.MaxInt, math.MaxInt},
				{math.MaxInt, math.MaxInt, 0, -5},
				{math.MaxInt, math.MaxInt, math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "zero weight cycle",
			n:    3,
			edges: [][]int{
				{0, 1, 0},
				{1, 0, 0},
				{1, 2, 2},
				{0, 2, 5},
			},
			want: [][]int{
				{0, 0, 2},
				{0, 0, 2},
				{math.MaxInt, math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "parallel edges",
			n:    3,
			edges: [][]int{
				{0, 1, -2},
				{0, 1, 5},
				{1, 2, 3},
				{0, 2, 10},
			},
			want: [][]int{
				{0, -2, 1},
				{math.MaxInt, 0, 3},
				{math.MaxInt, math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "no edges",
			n:    3,
			want: [][]int{
				{0, math.MaxInt, math.MaxInt},
				{math.MaxInt, 0, math.MaxInt},
				{math.MaxInt, math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "single vertex",
			n:    1,
			want: [][]int{{0}},
			ok:   true,
		},
		{
			name: "nonnegative self loops",
			n:    2,
			edges: [][]int{
				{0, 0, 5},
				{0, 1, 3},
				{1, 1, 0},
			},
			want: [][]int{
				{0, 3},
				{math.MaxInt, 0},
			},
			ok: true,
		},
		{
			name: "negative cycle",
			n:    3,
			edges: [][]int{
				{0, 1, 1},
				{1, 2, -2},
				{2, 0, 0},
			},
			ok: false,
		},
		{
			name: "negative cycle in disconnected component",
			n:    4,
			edges: [][]int{
				{0, 1, 2},
				{2, 3, -2},
				{3, 2, 1},
			},
			ok: false,
		},
		{
			name: "single vertex negative self loop",
			n:    1,
			edges: [][]int{
				{0, 0, -1},
			},
			ok: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := FloydWarshall(tt.n, tt.edges)
			if ok != tt.ok {
				t.Fatalf("ok=%v, want %v", ok, tt.ok)
			}
			if ok && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMST(t *testing.T) {
	tests := []struct {
		name  string
		n     int
		edges [][]int
		total int
		ok    bool
	}{
		{
			name: "basic",
			n:    5,
			edges: [][]int{
				{0, 1, 10},
				{1, 2, 10},
				{0, 2, 15},
				{2, 3, 3},
				{3, 4, 4},
				{0, 4, 30},
				{1, 4, 20},
			},
			total: 27,
			ok:    true,
		},
		{
			name: "negative edges",
			n:    3,
			edges: [][]int{
				{0, 1, -5},
				{1, 2, -3},
				{0, 2, 1},
			},
			total: -8,
			ok:    true,
		},
		{
			name: "disconnected",
			n:    4,
			edges: [][]int{
				{0, 1, 1},
				{2, 3, 2},
			},
			ok: false,
		},
		{
			name:  "single vertex",
			n:     1,
			edges: [][]int{},
			total: 0,
			ok:    true,
		},
	}

	algorithms := []struct {
		name string
		fn   func(int, [][]int) (int, bool)
	}{
		{"Prim", Prim},
		{"Kruskal", Kruskal},
	}

	for _, algo := range algorithms {
		for _, tt := range tests {
			t.Run(algo.name+"/"+tt.name, func(t *testing.T) {
				total, ok := algo.fn(tt.n, tt.edges)

				if ok != tt.ok {
					t.Fatalf("ok=%v, want %v", ok, tt.ok)
				}
				if ok && total != tt.total {
					t.Fatalf("total=%d, want %d", total, tt.total)
				}
			})
		}
	}
}
