package main

import (
	"fmt"
	"log"
	"time"

	"github.com/KevinJoiner/AdventOfCode/aoc"
)

var moves = [][2]int{
	{-1, -1}, {-1, 0}, {-1, 1},
	{0, -1} /*{0, 0}*/, {0, 1},
	{1, -1}, {1, 0}, {1, 1},
}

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
	count := 0
	for x := range rows {
		for y := range rows[x] {
			if isValid(x, y, rows) {
				count++
			}
		}
	}
	return count
}

func puzzle2(rows [][]byte) any {
	hadUpdates := true
	for hadUpdates {
		hadUpdates = false
		for x := range rows {
			for y := range rows[x] {
				if update(x, y, rows) {
					hadUpdates = true
				}
			}
		}
	}
	count := 0
	for x := range rows {
		for y := range rows[x] {
			if rows[x][y] == 'X' {
				count++
			}
		}
	}
	return count
}

func isValid(x, y int, rows [][]byte) bool {
	if rows[x][y] != '@' {
		return false
	}
	count := 0
	for _, move := range moves {
		nextX, nextY := move[0]+x, move[1]+y
		if 0 <= nextX && nextX < len(rows) && 0 <= nextY && nextY < len(rows[0]) {
			if rows[nextX][nextY] == '@' {
				count++
				if count == 4 {
					return false
				}
			}
		}
	}
	return true
}
func update(x, y int, rows [][]byte) bool {
	if rows[x][y] != '@' {
		return false
	}
	count := 0
	for _, move := range moves {
		nextX, nextY := move[0]+x, move[1]+y
		if 0 <= nextX && nextX < len(rows) && 0 <= nextY && nextY < len(rows[0]) {
			if rows[nextX][nextY] == '@' {
				count++
				if count == 4 {
					return false
				}
			}
		}
	}
	rows[x][y] = 'X'
	return true
}
