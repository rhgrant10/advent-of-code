package main

import (
	"bytes"
	"fmt"
	"os"
)

type Location struct {
	r, c int
}

func (l Location) Move(o Location) Location {
	return Location{l.r + o.r, l.c + o.c}
}

func (l Location) On(grid [][]byte) byte {
	return grid[l.r][l.c]
}

func (l Location) IsOn(grid [][]byte) bool {
	return 0 <= l.r && l.r < len(grid) && 0 <= l.c && l.c < len(grid[0])
}

var L = Location{0, -1}
var R = Location{0, 1}
var D = Location{1, 0}

type Node struct {
	loc  Location
	next *Node
}

type Queue struct {
	head *Node
	tail *Node
}

func (q Queue) IsEmpty() bool {
	return q.head == nil
}

func (q *Queue) Push(loc Location) {
	n := Node{loc, nil}
	if q.IsEmpty() {
		q.head = &n
	} else {
		q.tail.next = &n
	}
	q.tail = &n
}

func (q *Queue) Pop() Location {
	if q.IsEmpty() {
		panic("cannot pop from empty queue")
	}
	n := q.head
	q.head = q.head.next
	return n.loc
}

func part1(grid [][]byte) {
	var count int

	loc := Location{}
	for loc.On(grid) != 'S' {
		loc = loc.Move(R)
	}

	seen := make(map[Location]bool, 0)
	seen[loc] = true
	q := Queue{}

	flanks := []Location{L, R}
	q.Push(loc)
	for !q.IsEmpty() {
		curr := q.Pop()
		if curr.On(grid) == '^' {
			count += 1
			for _, dir := range flanks {
				n := curr.Move(dir)
				if n.IsOn(grid) && !seen[n] {
					seen[n] = true
					q.Push(n)
				}
			}
		} else {
			n := curr.Move(D)
			if n.IsOn(grid) && !seen[n] {
				seen[n] = true
				q.Push(n)
			}
		}
	}

	fmt.Println(count)
}

func backtrack(loc Location, grid [][]byte, memo map[Location]int) int {
	if count, ok := memo[loc]; ok {
		return count
	}
	if !loc.IsOn(grid) {
		return 0
	}

	for curr := loc.Move(D); curr.IsOn(grid); curr = curr.Move(D) {
		if curr.On(grid) == '^' {
			memo[loc] = backtrack(curr.Move(L), grid, memo) + backtrack(curr.Move(R), grid, memo)
			return memo[loc]
		}
	}
	memo[loc] = 1
	return memo[loc]
}

func part2(grid [][]byte) {
	loc := Location{}
	for loc.On(grid) != 'S' {
		loc = loc.Move(R)
	}
	var count int = backtrack(loc, grid, make(map[Location]int))
	fmt.Println(count)
}

func parse(filename string) [][]byte {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	grid := bytes.Split(bytes.Trim(data, "\n"), []byte("\n"))
	return grid
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
