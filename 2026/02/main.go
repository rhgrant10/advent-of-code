package main

import (
	"bytes"
	"fmt"
	"os"
)

var Values = map[byte]int{
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}
var ValuesIndex = map[int]byte{
	0: 'r',
	1: 'o',
	2: 'y',
	3: 'g',
	4: 'b',
	5: 'v',
}
var Size = len(Values)

func parse(filename string) [][]int {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	var cases [][]int
	for line := range bytes.Lines(data) {
		var values []int
		for _, b := range line {
			if i, ok := Values[b]; ok {
				values = append(values, i)
			}
		}
		cases = append(cases, values)
	}
	return cases
}

func part1(waypoints []int) {
	var distance int
	var pos int
	for _, wp := range waypoints {
		next := wp
		if next <= pos {
			next += Size
		}
		distance += next - pos
		pos = wp
	}
	fmt.Println(distance)
}

func part2(waypoints []int) {
	wpCounts := make(map[int]int)
	for _, wp := range waypoints {
		wpCounts[wp] += 1
	}

	var distance int
	var pos int
	for range len(waypoints) {
		next := pos
		for {
			if count, ok := wpCounts[next]; ok && count > 0 {
				wpCounts[next] -= 1
				nextPos := next
				if next <= pos {
					next += Size
				}
				distance += next - pos
				pos = nextPos
				break
			}
			next -= 1
			if next < 0 {
				next += Size
			}
		}
	}

	fmt.Println(distance)
}

func main() {
	filename := os.Args[1]
	cases := parse(filename)
	for _, input := range cases {
		part1(input)
	}
	for _, input := range cases {
		part2(input)
	}
}
