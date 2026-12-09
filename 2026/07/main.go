package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

type Coord struct {
	X, Y int
}

func (c Coord) Add(d Coord) Coord {
	return Coord{c.X + d.X, c.Y + d.Y}
}

func (c Coord) Neg() Coord {
	return Coord{-c.X, -c.Y}
}

func (c Coord) Scale(f float64) Coord {
	return Coord{
		int(math.Round(float64(c.X) * f)),
		int(math.Round(float64(c.Y) * f)),
	}
}

type Location interface {
	Resolve(Graph) Coord
}

type Graph map[string]Location

type KnownLocation struct {
	coord Coord
}

func (loc *KnownLocation) Resolve(_ Graph) Coord {
	return loc.coord
}

type RelativeLocation struct {
	offset Coord
	from   string
}

func (loc *RelativeLocation) Resolve(locs Graph) Coord {
	if _, ok := locs[loc.from]; !ok {
		panic(fmt.Errorf("could not find location %s", loc.from))
	}
	return locs[loc.from].Resolve(locs).Add(loc.offset)
}

type HalfwayLocation struct {
	a string
	b string
}

func (loc *HalfwayLocation) Resolve(locs Graph) Coord {
	if _, ok := locs[loc.a]; !ok {
		panic(fmt.Errorf("could not find location %s", loc.a))
	}
	if _, ok := locs[loc.b]; !ok {
		panic(fmt.Errorf("could not find location %s", loc.b))
	}
	a := locs[loc.a].Resolve(locs)
	b := locs[loc.b].Resolve(locs)
	d := b.Add(a.Neg())
	return a.Add(d.Scale(0.5))
}

type Stack struct {
}

func part1(tree Graph) {
	loc := tree["SHOVEL"].Resolve(tree)
	fmt.Printf("%d,%d\n", loc.X, loc.Y)
}

func part2(tree Graph) {
}

func parse(filename string) Graph {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	tree := make(Graph)
	for line := range strings.SplitSeq(strings.Trim(string(data), "\n "), "\n") {
		words := strings.Fields(line)
		label := words[0]
		if strings.Contains(line, " between ") {
			tree[label] = &HalfwayLocation{words[3], words[5]}
		} else if strings.Contains(line, " from ") {
			offset := Coord{}
			_, err := fmt.Sscanf(words[2], "%d,%d", &offset.X, &offset.Y)
			if err != nil {
				panic(err)
			}
			from := words[4]
			tree[label] = &RelativeLocation{offset, from}
		} else {
			coord := Coord{}
			_, err := fmt.Sscanf(words[3], "%d,%d", &coord.X, &coord.Y)
			if err != nil {
				panic(err)
			}
			tree[label] = &KnownLocation{coord}
		}
	}
	return tree
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
