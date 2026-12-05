package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Button interface {
	Press(int) int
}

type DigitButton struct {
	Digit int
}

func (b DigitButton) Press(input int) int {
	return input*10 + b.Digit
}

type MulButton struct {
	Value int
}

func (b MulButton) Press(input int) int {
	return input * b.Value
}

type DivButton struct {
	Value int
}

func (b DivButton) Press(input int) int {
	return input / b.Value
}

type ReplButton struct {
	From byte
	To   byte
}

func (b ReplButton) Press(input int) int {
	var digits = []byte(strconv.FormatInt(int64(input), 10))
	for i := range digits {
		if digits[i] == b.From {
			digits[i] = b.To
		}
	}
	output, err := strconv.ParseInt(string(digits), 10, 32)
	if err != nil {
		panic(err)
	}
	return int(output)
}

type OctButton struct{}

func (b OctButton) Press(input int) int {
	var octal = strconv.FormatInt(int64(input), 8)
	output, err := strconv.ParseInt(octal, 10, 32)
	if err != nil {
		panic(err)
	}
	return int(output)
}

type BkspButton struct{}

func (b BkspButton) Press(input int) int {
	return input / 10
}

func backtrack(display int, uniqueValues map[int]bool, buttons map[string]Button, depth int) {
	if depth > 3 {
		return
	}
	uniqueValues[display] = true
	for _, button := range buttons {
		backtrack(button.Press(display), uniqueValues, buttons, depth+1)
	}
}

type Node struct {
	Display int
}

type Stack []Node

func (s Stack) IsEmpty() bool {
	return len(s) == 0
}

func (s *Stack) Push(x Node) {
	*s = append(*s, x)
}

func (s *Stack) Pop() Node {
	top := len(*s) - 1
	if top < 0 {
		panic(fmt.Errorf("cannot pop from empty stack"))
	}
	x := (*s)[top]
	*s = (*s)[:top]
	return x
}

func part1(buttons map[string]Button) {
	uniqueValues := make(map[int]bool)
	backtrack(0, uniqueValues, buttons, 0)

	total := 0
	for value := range uniqueValues {
		total += value
	}
	fmt.Println(total)
}

func part2(buttons map[string]Button) {
	uniqueValues := make(map[int]bool)

	s := Stack{}
	s.Push(Node{0})
	for !s.IsEmpty() {
		curr := s.Pop()
		if _, ok := uniqueValues[curr.Display]; ok {
			continue
		}
		uniqueValues[curr.Display] = true
		for _, b := range buttons {
			display := b.Press(curr.Display)
			if display <= 9999 {
				s.Push(Node{Display: display})
			}
		}
	}

	total := 0
	for value := range uniqueValues {
		total += value
	}
	fmt.Println(total)
}

func parse(filename string) map[string]Button {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	buttons := make(map[string]Button)
	for code := range strings.SplitSeq(strings.Trim(string(data), "\n "), " ") {
		if code == "[oct]" {
			buttons[code] = OctButton{}
		} else if code == "[bksp]" {
			buttons[code] = BkspButton{}
		} else if strings.Contains(code, "->") {
			var from, to byte
			_, err := fmt.Sscanf(code, "[%c->%c]", &from, &to)
			if err != nil {
				panic(err)
			}
			buttons[code] = ReplButton{from, to}
		} else if strings.Contains(code, "*") {
			var digit int
			_, err := fmt.Sscanf(code, "[*%d]", &digit)
			if err != nil {
				panic(err)
			}
			buttons[code] = MulButton{digit}
		} else if strings.Contains(code, "/") {
			var digit int
			_, err := fmt.Sscanf(code, "[/%d]", &digit)
			if err != nil {
				panic(err)
			}
			buttons[code] = DivButton{digit}
		} else {
			var digit int
			_, err := fmt.Sscanf(code, "[%d]", &digit)
			if err != nil {
				panic(err)
			}
			buttons[code] = DigitButton{digit}
		}

	}
	return buttons
}

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
	part2(input)
}
