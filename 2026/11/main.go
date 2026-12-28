package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

func main() {
	filename := os.Args[1]
	input := parse(filename)
	part1(input)
}

func part1(instructions []Instruction) {
	acc := 2026
	for _, instruction := range instructions {
		acc = instruction.Perform(acc)
	}
	fmt.Println(acc)
}

type Operation interface {
	Do(int) int
}

type Condition interface {
	Check(int) bool
}

type Instruction struct {
	condition Condition
	operation Operation
}

func (instr Instruction) Perform(acc int) int {
	if instr.condition.Check(acc) {
		acc = instr.operation.Do(acc)
	}
	return acc
}

type AlwaysCondition struct{}

func (c AlwaysCondition) Check(acc int) bool {
	return true
}

type ThresholdCondition struct {
	threshold     int
	isGreaterThan bool
}

func (c ThresholdCondition) Check(acc int) bool {
	difference := acc - c.threshold
	return c.isGreaterThan == (difference > 0)
}

type AddOperation struct {
	rhs int
}

func (op AddOperation) Do(acc int) int {
	return acc + op.rhs
}

type SubtractOperation struct {
	lhs int
}

func (op SubtractOperation) Do(acc int) int {
	return op.lhs - acc
}

func parse(filename string) []Instruction {
	data, err := os.ReadFile(filename)
	if err != nil {
		panic(err)
	}

	instructions := []Instruction{}
	for _, line := range bytes.Split(bytes.Trim(data, "\n "), []byte("\n")) {
		terms := strings.Split(string(line), " ")
		instr := Instruction{}
		if len(terms) <= 5 {
			instr.condition = AlwaysCondition{}
		} else {
			cond := ThresholdCondition{}
			cond.isGreaterThan = terms[7] == ">"
			_, err := fmt.Sscanf(terms[8], "%d", &cond.threshold)
			if err != nil {
				panic(err)
			}
			instr.condition = cond
		}
		switch terms[3] {
		case "+":
			op := AddOperation{}
			_, err := fmt.Sscanf(terms[4], "%d", &op.rhs)
			if err != nil {
				panic(err)
			}
			instr.operation = op
		case "-":
			op := SubtractOperation{}
			_, err := fmt.Sscanf(terms[2], "%d", &op.lhs)
			if err != nil {
				panic(err)
			}
			instr.operation = op
		default:
			panic(fmt.Errorf("unknown operation %v in %v", terms[3], line))
		}
		instructions = append(instructions, instr)
	}
	return instructions
}
