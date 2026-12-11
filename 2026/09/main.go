package main

import (
	"bytes"
	"fmt"
	"maps"
	"os"
	"slices"
)

type Tile byte

type TileInfo struct {
	connectsLeftward  bool
	connectsRightward bool
	connectsUpward    bool
	connectsDownward  bool
}

var (
	UL  Tile = 'F'
	UR  Tile = '7'
	LL  Tile = 'L'
	LR  Tile = 'J'
	VT  Tile = '|'
	HT  Tile = '-'
	Obs Tile = '#'
	Dmg Tile = '.'
)

var tileInfo = map[Tile]TileInfo{
	UL:  {false, true, false, true},
	UR:  {true, false, false, true},
	LL:  {false, true, true, false},
	LR:  {true, false, true, false},
	VT:  {false, false, true, true},
	HT:  {true, true, false, false},
	Obs: {false, false, false, false},
}

func (t Tile) CanBeLeftOf(o Tile) bool {
	return tileInfo[t].connectsRightward && tileInfo[o].connectsLeftward
}

func (t Tile) CanBeRightOf(o Tile) bool {
	return tileInfo[t].connectsLeftward && tileInfo[o].connectsRightward
}

func (t Tile) CanBeAbove(o Tile) bool {
	return tileInfo[t].connectsDownward && tileInfo[o].connectsUpward
}

func (t Tile) CanBeBelow(o Tile) bool {
	return tileInfo[t].connectsUpward && tileInfo[o].connectsDownward
}

var basePrintTimes = map[Tile]int{
	VT: 2,
	HT: 3,
	UL: 5,
	UR: 7,
	LL: 11,
	LR: 13,
}

type TileOptions map[Tile]struct{}

func (o *TileOptions) Include(tiles ...Tile) {
	for _, t := range tiles {
		(*o)[t] = struct{}{}
	}
}

func (o *TileOptions) Eliminate(t Tile) int {
	delete((*o), t)
	return len(*o)
}

func (o TileOptions) KnownTile() Tile {
	tiles := []Tile{}
	for tile := range o {
		tiles = append(tiles, tile)
	}
	if len(tiles) == 1 {
		return tiles[0]
	} else {
		return Dmg
	}
}

func (o TileOptions) AreSingular() bool {
	return len(o) == 1
}

func (o TileOptions) List() []Tile {
	return slices.Collect(maps.Keys(o))
}

func (o *TileOptions) FilterByAbove(aboveOptions TileOptions) int {
	if aboveOptions.KnownTile() == Dmg {
		return 0
	}
	count := len(*o)
	for above := range aboveOptions {
		for _, possibility := range o.List() {
			if tileInfo[above].connectsDownward != tileInfo[possibility].connectsUpward {
				o.Eliminate(possibility)
			}
		}
	}
	return count - len(*o)
}

func (o *TileOptions) FilterByBelow(belowOptions TileOptions) int {
	if belowOptions.KnownTile() == Dmg {
		return 0
	}
	count := len(*o)
	for below := range belowOptions {
		for _, possibility := range o.List() {
			if tileInfo[below].connectsUpward != tileInfo[possibility].connectsDownward {
				o.Eliminate(possibility)
			}
		}
	}
	return count - len(*o)
}

func (o *TileOptions) FilterByLeft(leftOptions TileOptions) int {
	if leftOptions.KnownTile() == Dmg {
		return 0
	}
	count := len(*o)
	for left := range leftOptions {
		for _, possibility := range o.List() {
			if tileInfo[left].connectsRightward != tileInfo[possibility].connectsLeftward {
				o.Eliminate(possibility)
			}
		}
	}
	return count - len(*o)
}

func (o *TileOptions) FilterByRight(rightOptions TileOptions) int {
	if rightOptions.KnownTile() == Dmg {
		return 0
	}
	count := len(*o)
	for right := range rightOptions {
		for _, possibility := range o.List() {
			if tileInfo[right].connectsLeftward != tileInfo[possibility].connectsRightward {
				o.Eliminate(possibility)
			}
		}
	}
	return count - len(*o)
}

func AllOptions() TileOptions {
	tm := make(TileOptions)
	tm.Include(VT, HT, UL, UR, LL, LR)
	return tm
}

func SingularOption(tile Tile) TileOptions {
	tm := make(TileOptions)
	tm.Include(tile)
	return tm
}

type PCB struct {
	tiles []TileOptions
	width int
}

func (pcb PCB) NumRows() int {
	return len(pcb.tiles) / pcb.width
}

func (pcb PCB) NumCols() int {
	return pcb.width
}

func (p PCB) Show() {
	for r := 0; r < p.NumRows(); r += 1 {
		for c := 0; c < p.NumCols(); c += 1 {
			fmt.Printf("%c", p.tiles[p.indexOf(r, c)].KnownTile())
		}
		fmt.Println()
	}
}

func (pcb PCB) isInBounds(r, c int) bool {
	return r >= 0 && c >= 0 && r < pcb.NumRows() && c < pcb.NumCols()
}

func (pcb PCB) indexOf(r, c int) int {
	return r*pcb.width + c
}

func (pcb PCB) OptionsAt(r, c int) TileOptions {
	if !pcb.isInBounds(r, c) {
		return SingularOption(Obs)
	}
	i := pcb.indexOf(r, c)
	options := pcb.tiles[i]
	return options
}

func Repair(pcb *PCB) {
	count := 1
	for count > 0 {
		count = 0
		for r := 0; r < pcb.NumRows(); r += 1 {
			for c := 0; c < pcb.NumCols(); c += 1 {
				options := pcb.OptionsAt(r, c)
				if options.AreSingular() {
					continue
				}
				count += options.FilterByAbove(pcb.OptionsAt(r-1, c))
				count += options.FilterByBelow(pcb.OptionsAt(r+1, c))
				count += options.FilterByLeft(pcb.OptionsAt(r, c-1))
				count += options.FilterByRight(pcb.OptionsAt(r, c+1))
			}
		}
	}
}

func CalculatePrintTime(pcb *PCB) int {
	time := 0
	for r := 0; r < pcb.NumRows(); r += 1 {
		for c := 0; c < pcb.NumCols(); c += 1 {
			tile := pcb.OptionsAt(r, c).KnownTile()
			factor := r + 1000*c
			time += basePrintTimes[tile] * (1 + factor)
		}
	}
	return time
}

func part1(pcb PCB) {
	Repair(&pcb)
	time := CalculatePrintTime(&pcb)
	fmt.Println(time)
}

func part2(pcb PCB) {

}

func parse(filename string) PCB {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	data = bytes.Trim(data, "\n ")
	rowCount := 1 // there won't be a trailing newline
	tileOptions := []TileOptions{}
	for _, b := range data {
		switch b {
		case '\n':
			rowCount += 1
		case '.':
			tileOptions = append(tileOptions, AllOptions())
		default:
			tileOptions = append(tileOptions, SingularOption(Tile(b)))
		}
	}
	return PCB{tiles: tileOptions, width: len(tileOptions) / rowCount}
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
