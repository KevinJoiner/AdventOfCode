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
	intRows := norm(rows)
	count := 0
	for _, bank := range intRows {
		maxVal := 0
		secondMaxVal := 0
		for i, num := range bank {
			if num > maxVal && i < len(bank)-1 {
				maxVal = num
				secondMaxVal = 0
			} else if num > secondMaxVal {
				secondMaxVal = num
			}
		}
		count += maxVal*10 + secondMaxVal
	}
	return count
}

func puzzle2(rows [][]byte) any {
	intRows := norm(rows)
	count := 0
	for _, bank := range intRows {
		maxes := [12]int{}
		for i, num := range bank {
			if num > maxes[0] && i < len(bank)-11 {
				maxes = update(maxes, 0, num)
			} else if num > maxes[1] && i < len(bank)-10 {
				maxes = update(maxes, 1, num)
			} else if num > maxes[2] && i < len(bank)-9 {
				maxes = update(maxes, 2, num)
			} else if num > maxes[3] && i < len(bank)-8 {
				maxes = update(maxes, 3, num)
			} else if num > maxes[4] && i < len(bank)-7 {
				maxes = update(maxes, 4, num)
			} else if num > maxes[5] && i < len(bank)-6 {
				maxes = update(maxes, 5, num)
			} else if num > maxes[6] && i < len(bank)-5 {
				maxes = update(maxes, 6, num)
			} else if num > maxes[7] && i < len(bank)-4 {
				maxes = update(maxes, 7, num)
			} else if num > maxes[8] && i < len(bank)-3 {
				maxes = update(maxes, 8, num)
			} else if num > maxes[9] && i < len(bank)-2 {
				maxes = update(maxes, 9, num)
			} else if num > maxes[10] && i < len(bank)-1 {
				maxes = update(maxes, 10, num)
			} else if num > maxes[11] {
				maxes = update(maxes, 11, num)
			}
		}
		place := 1
		num := 0
		for i := range 12 {
			num += maxes[11-i] * place
			place *= 10
		}
		count += num
	}
	return count
}

func update(maxes [12]int, idx int, num int) [12]int {
	maxes[idx] = num
	val := len(maxes) - idx - 1
	for i := range val {
		maxes[i+idx+1] = 0
	}
	return maxes
}

func norm(rows [][]byte) [][]int {
	intRows := make([][]int, len(rows))
	for i, row := range rows {
		intRows[i] = make([]int, len(row))
		for j, b := range row {
			num, err := strconv.Atoi(string(b))
			if err != nil {
				panic("num conversion: " + err.Error())
			}
			intRows[i][j] = num
		}
	}
	return intRows
}
