package main

import (
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/KevinJoiner/AdventOfCode/aoc"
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

func puzzle1(rows [][]byte) any {
	count := map[int]int{}
	for _, row := range rows {
		v, _ := strconv.Atoi(string(row))
		count[v]++
	}
	f, s, t := aoc.LargeNumber, aoc.LargeNumber, aoc.LargeNumber
	fv, sv, tv := 0, 0, 0
	for k, v := range count {
		switch {
		case v <= f:
			tv = sv
			sv = fv
			fv = k
			t = s
			s = f
			f = v
		case v <= s:
			tv = sv
			sv = k
			t = s
			s = v
		case v <= t:
			tv = k
			t = v
		}

	}
	return fv * sv * tv
}

func puzzle2(rows [][]byte) any {
	return nil
}
