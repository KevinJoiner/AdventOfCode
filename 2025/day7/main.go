package main

import (
	"fmt"
	"log"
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
	rows, err = aoc.ReadLines("./input.txt")
	if err != nil {
		log.Fatal(err)
	}
	start = time.Now()
	output = puzzle2(rows)
	fmt.Println("Puzzle 2 output:", output)
	fmt.Println("Puzzle 2 Duration:", time.Since(start))
}

func puzzle1(rows [][]byte) any {
	splits := 0
	for row := range rows {
		for col, b := range rows[row] {
			switch b {
			case 'S':
				if row+1 < len(rows) && rows[row+1][col] == '.' {
					rows[row+1][col] = '|'
				}
			case '|':
				if row+1 < len(rows) {
					if rows[row+1][col] == '.' {
						rows[row+1][col] = '|'
					}
					if rows[row+1][col] == '^' {
						splits++
						if col-1 > 0 && rows[row+1][col-1] == '.' {
							rows[row+1][col-1] = '|'
						}
						if col+1 < len(rows[row]) && rows[row+1][col+1] == '.' {
							rows[row+1][col+1] = '|'
						}
					}
				}
			case '.':
				// do nothing
			case '^':
				// do nothing
			}
		}
	}
	return splits
}

func puzzle2(rows [][]byte) any {
	memo := map[[2]int]int{}
	for col, b := range rows[0] {
		if b == 'S' {
			return dfs(1, col, rows, memo)
		}
	}
	return -1
}
func dfs(row, col int, grid [][]byte, memo map[[2]int]int) int {
	if col < 0 || col == len(grid[0]) {
		return 0
	}
	if row == len(grid) {
		return 1
	}
	key := [2]int{row, col}
	val, ok := memo[key]
	if ok {
		return val
	}
	switch grid[row][col] {
	case '^':
		val = dfs(row, col+1, grid, memo) + dfs(row, col-1, grid, memo)

	case '.':
		val = dfs(row+1, col, grid, memo)
	}
	memo[key] = val
	return val
}
