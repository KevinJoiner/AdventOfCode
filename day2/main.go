package main

import (
	"fmt"
	"log"
	"math"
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
	count := 0
	ranges := norm(rows)
	for _, numRange := range ranges {
		// fmt.Println(numRange)
		curr := numRange[0]
		// if isValid(curr) {
		// 	count++
		// }
		// curr = next(curr)
		for curr <= numRange[1] {
			if isValid(curr) {
				count += curr
			}
			// count++
			// curr = next(curr)
			curr++
		}
	}
	return count
}

func puzzle2(rows [][]byte) any {
	isValid2(2121212121)
	count := 0
	ranges := norm(rows)
	for _, numRange := range ranges {
		curr := numRange[0]
		for curr <= numRange[1] {
			if isValid2(curr) {
				count += curr
			}
			curr++
		}
	}
	return count
}

func norm(rows [][]byte) [][2]int {
	strRanges := strings.Split(string(rows[0]), ",")
	ranges := make([][2]int, len(strRanges))
	for i, strRange := range strRanges {
		nums := strings.Split(strRange, "-")
		num1, err := strconv.Atoi(nums[0])
		if err != nil {
			panic("nums1 is not a number: " + err.Error())
		}
		num2, err := strconv.Atoi(nums[1])
		if err != nil {
			panic("nums2 is not a number: " + err.Error())
		}
		if num2 < num1 {
			num1, num2 = num2, num1
		}
		ranges[i] = [2]int{num1, num2}
	}
	return ranges
}

func isValid(num int) bool {
	digits := int(math.Log10(float64(num)) + 1)
	if digits&1 == 1 {
		return false
	}
	mid := int(math.Pow10(digits / 2))
	return num/mid == num%mid
}

func isValid2(num int) bool {
	digits := int(math.Log10(float64(num)) + 1)
	half := digits / 2
	for i := range half {
		chunk := half - i
		if digits%chunk != 0 {
			continue
		}

		curr := num
		numerator := int(math.Pow10(digits - chunk))
		equal := curr / numerator
		j := 2
		for j <= digits/chunk {
			curr = curr % numerator
			numerator = int(math.Pow10(digits - (chunk * j)))
			d := curr / numerator
			if d != equal {
				break
			}
			j++
		}
		if j > digits/chunk {
			return true
		}
	}
	return false
}
