package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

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

type GridVec struct {
	Pos, Dir Coord
}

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

func findStarts(grid [][]byte) []Coord {
	starts := []Coord{}
	for r, row := range grid {
		for c, cell := range row {
			if cell == '@' {
				starts = append(starts, Coord{r, c})
			}
		}
	}
	return starts
}

func placeRobots(grid [][]byte) int {
	count := 0
	for _, robot := range findStarts(grid) {
		moves, err := navigateToShelter(robot, grid)
		if err != nil {
			panic(err)
		}
		count += moves
	}
	return count
}

func makeVisitKey(coords []Coord) string {
	sb := strings.Builder{}
	for _, coord := range coords {
		sb.WriteString(fmt.Sprintf("%v", coord))
	}
	return sb.String()
}

func placeRobotsAtOnce(grid [][]byte) (int, error) {
	q := Queue[[]Coord]{}
	q.Put(findStarts(grid))
	level := 0
	width := 1
	visited := make(map[string]struct{})
	for !q.IsEmpty() {
		newWidth := 0
		for range width {
			currs := q.Get()
			visited[makeVisitKey(currs)] = struct{}{}
			all := true
			for _, curr := range currs {
				if curr.On(grid) != 'S' {
					all = false
					break
				}
			}
			if all {
				return level, nil
			}
			for _, d := range dirs {
				nexts := make([]Coord, len(currs))
				for i, curr := range currs {
					next := curr
					moved := curr.MoveBy(d)
					if moved.IsOn(grid) && moved.On(grid) != '#' {
						next = moved
					}
					nexts[i] = next
				}
				visitKey := makeVisitKey(nexts)
				if _, ok := visited[visitKey]; !ok {
					q.Put(nexts)
					newWidth++
				}
			}
		}
		level++
		width = newWidth
	}
	return 0, fmt.Errorf("could not place all robots")
}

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
