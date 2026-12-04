package main

import (
	"fmt"
	"os"
	"strings"
)

type Barcode []byte

func check(barcode Barcode, n int) bool {
	accumulator := make(Barcode, n)
	i := 0
	for i = range n {
		accumulator[i] = barcode[i]
	}
	for ; i < len(barcode); i++ {
		if barcode[i] == accumulator[i%n] || barcode[i] == '?' {
			continue
		} else if accumulator[i%n] == '?' {
			accumulator[i%n] = barcode[i]
		} else {
			return false
		}
	}
	return true
}

func getMinCost(barcode Barcode) int {
	n := 1
	for ; n <= len(barcode); n++ {
		if check(barcode, n) {
			break
		}
	}
	return n
}

func part1(barcodes []Barcode) {
	total := 0
	for _, barcode := range barcodes {
		total += getMinCost(barcode)
	}
	fmt.Println(total)
}

func part2(barcodes []Barcode) {
	var combined Barcode
	for _, barcode := range barcodes {
		combined = append(combined, barcode...)
	}
	var result = getMinCost(combined)
	fmt.Println(result)
}

func parse(filename string) []Barcode {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	var values []Barcode
	for line := range strings.Lines(string(data)) {
		var v []byte
		if _, err := fmt.Sscanf(line, "%s\n", &v); err != nil {
			panic(err)
		}
		values = append(values, v)
	}
	return values
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
