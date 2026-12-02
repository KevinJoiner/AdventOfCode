package main

import (
	"fmt"
	"log"
	"slices"
	"time"

	"github.com/KevinJoiner/AdventOfCode/aoc"
)

const (
	r = iota
	o
	y
	g
	b
	v
)

func main() {
	rows, err := aoc.ReadLines("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	start := time.Now()
	output := puzzle1(rows)
	fmt.Println("Puzzle 1 output:", output)
	fmt.Println("Puzzle 1 Duration:", time.Since(start))
	start = time.Now()
	output = puzzle2(rows)
	fmt.Println("Puzzle 2 output:", output)
	fmt.Println("Puzzle 2 Duration:", time.Since(start))
}

func toInt(by byte) int {
	switch by {
	case 'r':
		return r
	case 'o':
		return o
	case 'y':
		return y
	case 'g':
		return g
	case 'b':
		return b
	case 'v':
		return v
	}
	panic("bad input")
}

func puzzle1(rows [][]byte) any {
	program := rows[0]
	curr := r
	total := 0
	for _, nx := range program {
		next := toInt(nx)
		dist := next - curr
		if dist <= 0 {
			dist += 6
		}
		curr = next
		total += dist
	}
	return total
}

func puzzle2(rows [][]byte) any {
	row := rows[0]
	program := make([]int, len(row))
	for i, nx := range row {
		program[i] = toInt(nx)
	}
	slices.Sort(program)
	spot, _ := slices.BinarySearch(program, o)
	other := program[spot:]
	slices.Reverse(other)
	program = append(program[:spot], other...)
	curr := r
	total := 0
	for _, next := range program {
		dist := next - curr
		if dist <= 0 {
			dist += 6
		}
		curr = next
		total += dist
	}
	return total
}
