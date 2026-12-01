package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

func parse(filename string) []int {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	var values []int
	for line := range strings.Lines(string(data)) {
		var v int
		if _, err := fmt.Sscanf(line, "%d\n", &v); err != nil {
			panic(err)
		}
		values = append(values, v)
	}
	return values
}

func getCommon(ids []int, n int, cmpFactor int) int {
	counts := make(map[int]int)
	for _, id := range ids {
		counts[id] += 1
	}

	uniqueIds := make([]int, 0, len(counts))
	for id := range counts {
		uniqueIds = append(uniqueIds, id)
	}
	slices.SortFunc(uniqueIds, func(a, b int) int {
		return cmp.Compare(cmpFactor*counts[a], cmpFactor*counts[b])
	})

	result := 1
	for i := range n {
		result *= uniqueIds[i]
	}
	return result
}

func part1(ids []int) {
	result := getCommon(ids, 3, -1)
	fmt.Println(result)
}

func part2(ids []int) {
	result := getCommon(ids, 3, 1)
	fmt.Println(result)
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
