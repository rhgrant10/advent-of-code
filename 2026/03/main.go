package main

import (
	"fmt"
	"os"
	"strings"
)

type Grid [][]bool

func parse(filename string) []Grid {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	var grids []Grid
	var grid Grid
	for line := range strings.Lines(string(data)) {
		var row []bool
		for _, cell := range line {
			switch cell {
			case '#':
				row = append(row, true)
			case '.':
				row = append(row, false)
			}
		}
		if len(row) > 0 {
			grid = append(grid, row)
		} else {
			grids = append(grids, grid)
			grid = make(Grid, 0)
		}
	}
	if len(grid) > 0 {
		grids = append(grids, grid)
	}
	return grids
}

func part1(grid Grid) {
	result := 0
	size := len(grid)

	for n := 1; n <= size; n++ {
		for r := range size - n {
			for c := range size - n {
				if grid[r][c] && grid[r+n][c+n] && grid[r+n][c] && grid[r][c+n] {
					result += 1
				}
			}
		}
	}

	fmt.Println(result)
}

type Cell struct {
	R, C int
}

func (c Cell) IsWithin(size int) bool {
	return 0 <= c.R && c.R < size && 0 <= c.C && c.C < size
}

func getCorners(s Cell, d1, d2 int, size int) ([]Cell, error) {
	var corners = []Cell{
		s,
		{s.R + d2, s.C + d1},
		{s.R + d1 + d2, s.C + d1 - d2},
		{s.R + d1, s.C - d2},
	}
	var err error
	for _, c := range corners {
		if !c.IsWithin(size) {
			err = fmt.Errorf("corner out of bounds: %v", corners)
			break
		}
	}
	return corners, err
}

func part2(grid Grid) {
	result := 0
	size := len(grid)

	// O(size^4) :(
	for n1 := 1; n1 <= size; n1++ {
		for n2 := 0; n2 <= size; n2++ {
			for r := range size {
				for c := range size {
					corners, err := getCorners(Cell{r, c}, n1, n2, size)
					if err != nil {
						continue
					}
					count := 1
					for _, c := range corners {
						if !grid[c.R][c.C] {
							count = 0
							break
						}
					}
					result += count
				}
			}
		}
	}

	fmt.Println(result)
}

func main() {
	filename := os.Args[1]
	for i, grid := range parse(filename) {
		fmt.Printf("part 1, grid %d: ", i+1)
		part1(grid)
	}
	fmt.Println()
	for i, grid := range parse(filename) {
		fmt.Printf("part 2, grid %d: ", i+1)
		part2(grid)
	}
}
