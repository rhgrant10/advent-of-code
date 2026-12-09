package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

/*
 * Graph of light IDs
 */

type Graph struct {
	nodes map[int]struct{}
	adj   map[int]map[int]struct{}
}

func NewGraph() Graph {
	g := Graph{}
	g.nodes = make(map[int]struct{})
	g.adj = make(map[int]map[int]struct{})
	return g
}

func (g *Graph) addEdge(i, j int) {
	if _, ok := g.adj[i]; !ok {
		g.adj[i] = make(map[int]struct{})
	}
	g.adj[i][j] = struct{}{}
	g.nodes[i] = struct{}{}
}

func (g *Graph) delEdge(i, j int) {
	delete(g.adj[i], j)
	if len(g.adj[i]) == 0 {
		delete(g.adj, i)
	}
}

func (g *Graph) AddEdge(i, j int) {
	g.addEdge(i, j)
	g.addEdge(j, i)
}

func (g *Graph) DelEdge(i, j int) {
	g.delEdge(i, j)
	g.delEdge(j, i)
}

func (g Graph) DegreeOf(i int) int {
	return len(g.adj[i])
}

func (g Graph) Nodes() []int {
	nodes := make([]int, 0, len(g.nodes))
	for n := range g.nodes {
		nodes = append(nodes, n)
	}
	return nodes
}

func (g Graph) Neighbors(i int) []int {
	nodes := make([]int, 0, len(g.Nodes()))
	for j := range g.adj[i] {
		nodes = append(nodes, j)
	}
	return nodes
}

func (g *Graph) DelNode(i int) {
	neighbors := g.Neighbors(i)
	for _, j := range neighbors {
		g.delEdge(j, i)
	}
	delete(g.adj, i)
	delete(g.nodes, i)
}

/*
 * Queue for light IDs
 */

type node struct {
	value int
	next  *node
}

type Queue struct {
	head, tail *node
	size       int
}

func (q *Queue) Put(value int) {
	node := &node{value: value}
	if !q.IsEmpty() {
		q.tail.next = node
	} else {
		q.head = node
	}
	q.tail = node
	q.size += 1
}

func (q *Queue) Get() int {
	if q.head == nil {
		panic("cannot get from an empty queue")
	}
	head := q.head
	q.head = q.head.next
	q.size -= 1
	return head.value
}

func (q Queue) IsEmpty() bool {
	return q.head == nil
}

/*
 * Coord
 */

type Coord struct {
	X, Y int
}

/*
 * Transformation maths
 */

type AffineTransform struct {
	A [2][2]float64
	B [2]float64
}

func (t *AffineTransform) Transform(p Coord) Coord {
	x := t.A[0][0]*float64(p.X) + t.A[0][1]*float64(p.Y) + t.B[0]
	y := t.A[1][0]*float64(p.X) + t.A[1][1]*float64(p.Y) + t.B[1]
	return Coord{
		X: int(math.Round(x)),
		Y: int(math.Round(y)),
	}
}

func doGaussJordanElimination(mat [3][5]float64) [3][2]float64 {
	for k := range 3 {
		// find max pivot from row k down
		maxPivotBelow := math.Abs(mat[k][k])
		maxRowIndex := k
		for r := k + 1; r < 3; r += 1 {
			if math.Abs(mat[r][k]) > maxPivotBelow {
				maxPivotBelow = math.Abs(mat[r][k])
				maxRowIndex = r
			}
		}
		// swap rows so row k has largest pivot found above
		if maxRowIndex != k {
			for j := k; j < 5; j += 1 {
				mat[k][j], mat[maxRowIndex][j] = mat[maxRowIndex][j], mat[k][j]
			}
		}
		// divide row k by its pivot
		pivot := mat[k][k]
		for j := k; j < 5; j += 1 {
			mat[k][j] /= pivot
		}
		// update rows
		for i := range 3 {
			if i == k {
				continue
			}
			v := mat[i][k]
			for j := k; j < 5; j += 1 {
				mat[i][j] -= v * mat[k][j]
			}
		}
	}
	return [3][2]float64{
		[2]float64(mat[0][3:]),
		[2]float64(mat[1][3:]),
		[2]float64(mat[2][3:]),
	}
}

type PointPair struct {
	In, Out Coord
}

func calculateTransformation(a, b, c PointPair) AffineTransform {
	var r [3][2]float64 = doGaussJordanElimination([3][5]float64{
		{float64(a.In.X), float64(a.In.Y), 1, float64(a.Out.X), float64(a.Out.Y)},
		{float64(b.In.X), float64(b.In.Y), 1, float64(b.Out.X), float64(b.Out.Y)},
		{float64(c.In.X), float64(c.In.Y), 1, float64(c.Out.X), float64(c.Out.Y)},
	})
	return AffineTransform{
		A: [2][2]float64{
			{r[0][0], r[1][0]},
			{r[0][1], r[1][1]},
		},
		B: [2]float64{
			r[2][0],
			r[2][1],
		},
	}
}

/*
 * Part 2 helpers
 */

func locateLights(graph Graph) map[int]Coord {
	// we're building a map of coordinates by light id
	coordinates := make(map[int]Coord)

	// we'll start from the first corner we find
	origin := Coord{0, 0}
	corner := 0
	for _, n := range graph.Nodes() {
		if graph.DegreeOf(n) == 2 {
			corner = n
			break
		}
	}

	// we need to be able to know if a coordinate has been used already
	coordIndex := make(map[Coord]int)

	// bfs from the corner
	queue := Queue{}
	queue.Put(corner)
	for !queue.IsEmpty() {
		curr := queue.Get()
		if _, ok := coordinates[curr]; ok {
			continue
		}
		// we key on the number of adjacent lights that have been located
		located := make([]Coord, 0)
		unlocated := make([]int, 0)
		for _, n := range graph.Neighbors(curr) {
			if parent, ok := coordinates[n]; ok {
				located = append(located, parent)
			} else {
				unlocated = append(unlocated, n)
			}
		}
		// unlocated lights must be processed later
		for _, n := range unlocated {
			queue.Put(n)
		}
		var coord Coord
		switch len(located) {
		case 0:
			// no located neighbors means this must be the origin
			coord = origin
		case 1:
			// one located neighbor means this must be on the edge, but
			// there are two cases
			if located[0] == origin {
				// guess and check to get the edge going from origin
				possibles := []Coord{{1, 0}, {0, 1}}
				for _, coord = range possibles {
					if _, ok := coordIndex[coord]; !ok {
						break
					}
				}
			} else {
				// increment based on which edge its on
				if located[0].X == 0 {
					coord = Coord{0, located[0].Y + 1}
				} else {
					coord = Coord{located[0].X + 1, 0}
				}
			}
		case 2:
			// two located neighbors means this is in the interior
			coord.X = max(located[0].X, located[1].X)
			coord.Y = max(located[0].Y, located[1].Y)
		default:
			panic("no light should have 3 mapped parents yet")
		}
		coordinates[curr] = coord
		coordIndex[coord] = curr
	}
	return coordinates
}

/*
 * ----- part 1 and 2 -------
 */

func part1(graph Graph) {
	// remove edges until there's only 1 light left
	for len(graph.Nodes()) > 1 {
		toRemove := make([]int, 0)
		for _, i := range graph.Nodes() {
			d := graph.DegreeOf(i)
			if d < 4 {
				toRemove = append(toRemove, i)
			}
		}
		for _, n := range toRemove {
			graph.DelNode(n)
		}
	}

	// should be just one
	for _, n := range graph.Nodes() {
		fmt.Println(n)
	}
}

func part2(graph Graph) {
	coordinates := locateLights(graph)
	t := calculateTransformation(
		PointPair{coordinates[1], Coord{47, 30}},
		PointPair{coordinates[2], Coord{29, 59}},
		PointPair{coordinates[3], Coord{56, 35}},
	)
	result := t.Transform(coordinates[2026])
	fmt.Printf("%d,%d\n", result.X, result.Y)
}

func parse(filename string) Graph {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	graph := NewGraph()
	for line := range strings.SplitSeq(strings.Trim(string(data), "\n "), "\n") {
		pairs := strings.Split(line, "-")
		i, err := strconv.Atoi(pairs[0])
		if err != nil {
			panic(err)
		}
		for number := range strings.SplitSeq(pairs[1], ",") {
			j, err := strconv.Atoi(number)
			if err != nil {
				panic(err)
			}
			graph.AddEdge(i, j)
		}
	}
	return graph
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	input = parse(filename) // part1 is destructive
	part2(input)
}
