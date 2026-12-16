package main

import (
	"bytes"
	"cmp"
	"container/heap"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

// region Coord
type Coord struct {
	R, C int
}

func (c Coord) MoveBy(o Coord) Coord {
	return Coord{c.R + o.R, c.C + o.C}
}

func (c Coord) On(grid [][]byte) byte {
	return grid[c.R][c.C]
}

func (c Coord) IsOn(grid [][]byte) bool {
	return len(grid) > 0 && c.R >= 0 && c.C >= 0 && c.R < len(grid) && c.C < len(grid[0])
}

var dirs = []Coord{
	{-1, 0},
	{1, 0},
	{0, -1},
	{0, 1},
}

// endregion Coord

// region Queue
type node[T any] struct {
	item T
	next *node[T]
}

type Queue[T any] struct {
	head, tail *node[T]
}

func (q Queue[T]) IsEmpty() bool {
	return q.head == nil
}

func (q *Queue[T]) Get() T {
	if q.head == nil {
		panic(fmt.Errorf("queue is empty"))
	}
	node := q.head
	q.head = node.next
	return node.item
}

func (q *Queue[T]) Put(item T) {
	node := &node[T]{item, nil}
	if !q.IsEmpty() {
		q.tail.next = node
	} else {
		q.head = node
	}
	q.tail = node
}

// endregion Queue

// region Priority Queue
type queueState struct {
	coords []Coord
	level  int
}

type item struct {
	value    queueState
	index    int
	priority int
}

type PriorityQueue []*item

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1
	*pq = old[0 : n-1]
	return item
}

// endregion Priority Queue

// region Common Helpers
func find(target byte, grid [][]byte) []Coord {
	results := []Coord{}
	for r, row := range grid {
		for c, cell := range row {
			if cell == target {
				results = append(results, Coord{r, c})
			}
		}
	}
	slices.SortFunc(results, func(a, b Coord) int {
		return cmp.Compare(a.C, b.C)
	})
	return results
}

// endregion Common Helpers

// region Part 1 Helpers
func navigateToShelter(start Coord, grid [][]byte) (int, error) {
	q := Queue[Coord]{}
	q.Put(start)
	level := 0
	width := 1
	visited := make(map[Coord]struct{})
	for !q.IsEmpty() {
		newWidth := 0
		for range width {
			curr := q.Get()
			visited[curr] = struct{}{}
			if curr.On(grid) == 'S' {
				return level, nil
			}
			for _, d := range dirs {
				n := curr.MoveBy(d)
				if n.IsOn(grid) && n.On(grid) != '#' {
					if _, ok := visited[n]; !ok {
						q.Put(n)
						newWidth += 1
					}
				}
			}
		}
		level += 1
		width = newWidth
	}

	return 0, fmt.Errorf("could not find shelter")
}

func placeRobots(grid [][]byte) int {
	count := 0
	for _, robot := range find('@', grid) {
		moves, err := navigateToShelter(robot, grid)
		if err != nil {
			panic(err)
		}
		count += moves
	}
	return count
}

// endregion Part 1 Helpers

// region Part 2 Helpers
func makeVisitKey(coords []Coord) string {
	sb := strings.Builder{}
	for _, coord := range coords {
		fmt.Fprintf(&sb, "%v", coord)
	}
	return sb.String()
}

func calculateCost(sources []Coord, destinations []Coord) int {
	maxCost := 0
	for i := range sources {
		dr := math.Abs(float64(destinations[i].R - sources[i].R))
		dc := math.Abs(float64(destinations[i].C - sources[i].C))
		cost := int(dr + dc)
		maxCost = max(cost, maxCost)
	}
	return maxCost
}

// use A-Star to navigate all robots to the goals
// the state we need to track for visitation is the combined
// position of all robots, so we use a custom key for it, and
// the cost function is max distance to the goals
func placeRobotsAtOnce(grid [][]byte) (int, error) {
	q := PriorityQueue{}
	heap.Init(&q)
	starts := find('@', grid)
	goals := find('S', grid)
	heap.Push(&q, &item{
		value: queueState{
			coords: starts,
			level:  0,
		},
		priority: calculateCost(starts, goals),
	})
	visited := make(map[string]struct{})
	for q.Len() > 0 {
		state := heap.Pop(&q).(*item).value
		visited[makeVisitKey(state.coords)] = struct{}{}
		all := true
		for _, curr := range state.coords {
			if curr.On(grid) != 'S' {
				all = false
				break
			}
		}
		if all {
			return state.level, nil
		}
		for _, d := range dirs {
			nexts := make([]Coord, len(state.coords))
			for i, curr := range state.coords {
				next := curr
				moved := curr.MoveBy(d)
				if moved.IsOn(grid) && moved.On(grid) != '#' {
					next = moved
				}
				nexts[i] = next
			}
			visitKey := makeVisitKey(nexts)
			if _, ok := visited[visitKey]; !ok {
				heap.Push(&q, &item{
					value: queueState{
						coords: nexts,
						level:  state.level + 1,
					},
					priority: state.level + calculateCost(nexts, goals),
				})
			}
		}
	}
	return 0, fmt.Errorf("could not place all robots")
}

// endregion Part 2 Helpers

func part1(grids [][][]byte) {
	instructionCounts := []int{}
	for _, grid := range grids {
		instructionCounts = append(instructionCounts, placeRobots(grid))
	}
	result := 1
	for _, count := range instructionCounts {
		result *= count
	}
	fmt.Println(result)
}

func part2(grids [][][]byte) {
	instructionCounts := []int{}
	for _, grid := range grids {
		count, err := placeRobotsAtOnce(grid)
		if err != nil {
			panic(err)
		}
		instructionCounts = append(instructionCounts, count)
	}
	result := 1
	for _, count := range instructionCounts {
		result *= count
	}
	fmt.Println(result)
}

func parse(filename string) [][][]byte {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	lines := bytes.Split(bytes.Trim(data, "\n "), []byte{'\n'})
	grids := [][][]byte{}
	grid := [][]byte{}
	for _, line := range lines {
		if !bytes.Contains(line, []byte{'#'}) {
			grids = append(grids, grid)
			grid = [][]byte{}
		} else {
			grid = append(grid, line)
		}
	}
	grids = append(grids, grid)
	return grids
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
