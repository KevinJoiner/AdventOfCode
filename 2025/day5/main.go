package main

import (
	"cmp"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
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
	input := norm(rows)
	count := 0
	input.ranges = overlapingIntervals(input.ranges)
	for _, id := range input.ids {
		idx, found := slices.BinarySearchFunc(input.ranges, id, func(a [2]int, b int) int {
			return cmp.Compare(a[0], b)
		})
		if found || (idx != 0 && input.ranges[idx-1][1] >= id) {
			count++
		}
	}
	return count
}

func puzzle2(rows [][]byte) any {
	input := norm(rows)
	input.ranges = overlapingIntervals(input.ranges)
	count := 0
	for _, intv := range input.ranges {
		count += intv[1] - intv[0] + 1
	}
	return count
}

type Input struct {
	ranges [][2]int
	ids    []int
}

func norm(rows [][]byte) Input {
	start := 0
	var input Input
	for i, row := range rows {
		strRow := string(row)
		if strRow == "" {
			start = i + 1
			break
		}
		strs := strings.Split(strRow, "-")
		num1, err := strconv.Atoi(strs[0])
		if err != nil {
			panic("strs[0]: " + err.Error())
		}
		num2, err := strconv.Atoi(strs[1])
		if err != nil {
			panic("strs[1]: " + err.Error())
		}
		input.ranges = append(input.ranges, [2]int{num1, num2})
	}
	for i := start; i < len(rows); i++ {
		num1, err := strconv.Atoi(string(rows[i]))
		if err != nil {
			panic("strs[0]: " + err.Error())
		}
		input.ids = append(input.ids, num1)
	}
	return input
}

func overlapingIntervals(intervals [][2]int) [][2]int {
	slices.SortFunc(intervals, func(a, b [2]int) int {
		res := cmp.Compare(a[0], b[0])
		if res != 0 {
			return res
		}
		return -cmp.Compare(a[1], b[1])
	})
	ret := [][2]int{intervals[0]}
	for _, intv := range intervals[1:] {
		if intv[0] > ret[len(ret)-1][1] {
			ret = append(ret, intv)
			continue
		}
		ret[len(ret)-1][1] = max(ret[len(ret)-1][1], intv[1])
	}
	return ret
}
