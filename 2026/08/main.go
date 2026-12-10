package main

import (
	"fmt"
	"os"
	"strings"
)

type Params struct {
	Seed   string
	Start  int
	Length int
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

func createPasswordData(params Params) string {
	data := []byte(params.Seed)
	for n := 1; len(data) < params.Start+params.Length; n++ {
		for i := 2 * (n - 1); i >= n-1; i-- {
			data = append(data, data[i])
		}
	}
	return string(data)
}

func extractPassword(data string, params Params) string {
	i := params.Start - 1
	j := i + params.Length
	return data[i:j]
}

func part1(params Params) {
	data := createPasswordData(params)
	password := extractPassword(data, params)
	fmt.Println(password)
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
}
