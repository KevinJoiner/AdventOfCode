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
	last := 50
	cnt := 0
	for _, row := range rows {
		last = rotate(last, row)
		if last == 0 {
			cnt++
		}
	}
	return cnt
}

func puzzle2(rows [][]byte) any {
	last := 50
	cnt := 0
	for _, row := range rows {
		var clicks int
		last, clicks = rotate2(last, row)
		fmt.Println(string(row), last, clicks)
		cnt += clicks
	}
	return cnt
}

func rotate(start int, combo []byte) int {
	sign := 1
	if combo[0] == 'L' {
		sign = -1
	}
	dist, err := strconv.Atoi(string(combo[1:]))
	if err != nil {
		panic("invalid input string: " + err.Error())
	}
	pnt := ((start + (sign * dist)) % 100)
	if pnt < 0 {
		pnt += 100
	}

	return pnt
}

func rotate2(start int, combo []byte) (int, int) {
	sign := 1
	if combo[0] == 'L' {
		sign = -1
	}
	dist, err := strconv.Atoi(string(combo[1:]))
	if err != nil {
		panic("invalid input string: " + err.Error())
	}
	pnt := (start + (sign * dist))
	// fmt.Println(pnt)
	clicks := sign * pnt / 100
	pnt = pnt % 100

	if pnt < 0 {
		if start != 0 {
			clicks++
		}
		pnt += 100
	}
	if pnt == 0 && sign == -1 {
		clicks++
	}
	// fmt.Println(pnt)
	return pnt, clicks
}
