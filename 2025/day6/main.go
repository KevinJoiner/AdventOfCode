package main

import (
	"bytes"
	"fmt"
	"log"
	"slices"
	"strconv"
	"time"
	"unicode"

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

type Input struct {
	digits [][]int
	ops    []byte
}
type Input2 struct {
	digits [][]int
	ops    []Op
}
type Op struct {
	idx       int
	operation byte
}

func (o Op) call(result, digit int) int {
	switch o.operation {
	case '+':
		result += digit
	case '*':
		result *= digit
	default:
		panic("what is event that: " + string(o.operation))
	}
	return result
}

func puzzle1(rows [][]byte) any {
	input := norm(rows)
	total := 0
	for i, op := range input.ops {
		result := input.digits[i][0]
		for _, digit := range input.digits[i][1:] {
			switch op {
			case '+':
				result += digit
			case '*':
				result *= digit
			default:
				panic("what is event that: " + string(op))
			}
		}
		total += result
	}
	return total
}

func puzzle2(rows [][]byte) any {
	input := norm2(rows)
	total := 0
	for i, op := range input.ops {
		result := input.digits[i][0]
		for _, digit := range input.digits[i][1:] {
			result = op.call(result, digit)
		}
		total += result
	}
	return total
}

func norm(rows [][]byte) Input {
	var input Input
	opsB := bytes.FieldsFunc(rows[len(rows)-1], unicode.IsSpace)
	input.ops = make([]byte, len(opsB))
	for i := range opsB {
		if len(opsB[i]) > 1 {
			panic("too big  " + string(opsB[i]))
		}
		input.ops[i] = opsB[i][0]
	}
	input.digits = make([][]int, len(input.ops))
	for _, row := range rows[:len(rows)-1] {
		digitsB := bytes.FieldsFunc(row, unicode.IsSpace)
		for i := range digitsB {
			digit, err := strconv.Atoi(string(digitsB[i]))
			if err != nil {
				panic("digits conv " + string(digitsB[i]) + ": " + err.Error())
			}
			input.digits[i] = append(input.digits[i], digit)
		}
	}

	return input
}

func norm2(rows [][]byte) Input2 {
	var input Input2
	for i, b := range rows[len(rows)-1] {
		if b == ' ' {
			continue
		}
		input.ops = append(input.ops, Op{
			idx:       i,
			operation: b,
		})
	}

	input.digits = make([][]int, len(input.ops))
	lastIdx := len(rows[0]) - 1
	for i, op := range slices.Backward(input.ops) {
		currIdx := lastIdx
		lastIdx = op.idx - 2
		for currIdx >= op.idx {
			num := 0
			tens := 1
			for _, row := range slices.Backward(rows[:len(rows)-1]) {
				if row[currIdx] == ' ' {
					tens = 1
					continue
				}
				num += bToN(row[currIdx]) * tens
				tens *= 10
			}
			input.digits[i] = append(input.digits[i], num)
			currIdx--
		}

	}

	return input
}

func bToN(b byte) int {
	switch b {
	case ' ', '0':
		return 0
	case '1':
		return 1
	case '2':
		return 2
	case '3':
		return 3
	case '4':
		return 4
	case '5':
		return 5
	case '6':
		return 6
	case '7':
		return 7
	case '8':
		return 8
	case '9':
		return 9
	default:
		panic(string(b))
	}
}
