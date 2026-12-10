package main

import (
	"fmt"
	"math"
	"os"
	"strings"
)

/*
We leverage the fact that the indexes appended follow a triangular pattern. With
a bit of work, we can use an iterative process to work our way from large indexes
back to indexes that are in the given seed, and thus know the letter at some large
index without having to generate everything up to that index.

	 n | T(n)
	 1 |   1  |   0
	 2 |   3  |   2,  1
	 3 |   6  |   4,  3,  2
	 4 |  10  |   6,  5,  4,  3
	 5 |  15  |   8,  7,  6,  5,  4
	 6 |  21  |  10,  9,  8,  7,  6,  5
	 7 |  28  |  12, 11, 10,  9,  8,  7,  6
	 8 |  36  |  14, 13, 12, 11, 10,  9,  8,  7
	 9 |  45  |  16, 15, 14, 13, 12, 11, 10,  9,  8
	10 |  55  |  18, 17, 16, 15, 14, 13, 12, 11, 10,  9
	11 |  66  |  20, 19, 18, 17, 16, 15, 14, 13, 12, 11, 10
	12 |  78  |  22, 21, 20, 19, 18, 17, 16, 15, 14, 13, 12, 11
	13 |  91  |  24, 23, 22, 21, 20, 19, 18, 17, 16, 15, 14, 13, 12

Each iteration calculates which level of the triangluar numbers it exists on
using the following formula:

	ceil(((8*x+1)^0.5-1)/2)

then it calculates its offset between T(n-1) and T(n) to get the index added.
This is repeated until the index is less than the length of the seed, at
which point it can be used directly.

example 1:

		abcdeacbed
	    0123456789
		      ^
		find 7th letter (c at index 6)
		7th letter is 2nd number appended (because len(seed) == 5)
		2 is between which two triangle numbers? 1 and 3
		so the level runs from 3-1=2 to 3 (inclusive)
		therefore 2 the 0th number in the "3 level"
		the "3 level" ends at T(2) (because T(2) == 3) so n == 2
		2(n - 1) = 2
		therefore the appended indexes in the level start at 2
		2 - 0 = 2, which is our appended index
		seed[2] == 'c'
		therefore the 7th letter must be 'c'

example 2:
	                                                           |
	abcdeacbedccaedebcaecdebcaaccdebcdeaccdebbedeaccdeacbedeaccdceacbedeacc
	01234567890123456789012345678901234567890123456789012345678901234567890
	0         1         2         3         4         5        |6         7
															   ^
	find the 60th letter
	its the 55th letter appended (because len(seed) == 5)
	55 is right at T(10)
	level 10 has 10 numbers, so 55-10+1=46 to 55 (inclusive)
	level 10 starts at 2(10-1)=18
	46(0) 47(1) 48(2) 49(3) 50(4) 51(5) 52(6) 53(7) 54(8) 55(9)
	so the appended index is 18-9=9
	9 > len(seed), so we repeat

	9th index is the 10th letter
	10th letter is the 5th letter appended (len(seed) == 5)
	5 is 1 short of T(3) = 6
	level T(3) starts at 2(3-1)=4 and has 3 elements
	(3-1)-(6-5) = 1
	so the appended index is 3
	3 < len(seed), so we have our answer
	seed[3] == 'd'

*/

type Params struct {
	Seed   string
	Start  int64
	Length int64
}

func (p Params) Lowerbound() int64 {
	return p.Start - 1
}

func (p Params) Upperbound() int64 {
	return p.Lowerbound() + p.Length
}

func calculatePassword(params Params) string {
	password := []byte{}
	for i := params.Lowerbound(); i < params.Upperbound(); i++ {
		index := calculateSeedIndex(i, int64(len(params.Seed)))
		password = append(password, params.Seed[index])
	}
	return string(password)
}

// Calculate the nth triangular number
func T(n int64) int64 {
	return n * (n + 1) / 2
}

// Calculate which real value of n gives T(n) = x for some x
func InvT(x int64) float64 {
	return (math.Sqrt(8*float64(x)+1) - 1) / 2
}

func calculateSeedIndex(index int64, length int64) int64 {
	// calculate appended index
	for index >= length {
		// look for the nth *appended* index
		index -= length - 1
		n := int64(math.Ceil(InvT(index)))
		// exists somewhere between T(n-1) and T(n)
		offset := (n - 1) - (T(n) - index)
		index = 2*(n-1) - offset
	}
	return index
}

func part1(params Params) {
	password := calculatePassword(params)
	fmt.Println(password)
}

func part2(params Params) {
	params.Start += 100000000000000
	password := calculatePassword(params)
	fmt.Println(password)
}

func parse(filename string) Params {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	params := Params{}
	for _, line := range strings.Split(strings.Trim(string(data), "\n "), "\n") {
		if key, value, found := strings.Cut(line, ": "); !found {
			panic(fmt.Errorf("invalid input line format: %s", line))
		} else if key == "Seed" {
			params.Seed = value
		} else if key == "Password start" {
			if _, err := fmt.Sscanf(value, "%d", &params.Start); err != nil {
				panic(err)
			}
		} else if key == "Password length" {
			if _, err := fmt.Sscanf(value, "%d", &params.Length); err != nil {
				panic(err)
			}
		} else {
			panic(fmt.Errorf("invalid key on line: %s", line))
		}
	}
	return params
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
