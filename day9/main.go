package main

import (
	"bytes"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"time"

	"github.com/KevinJoiner/AdventOfCode/aoc"
)

var moves = [][2]int{
	/*{-1, -1}*/ {-1, 0}, /*{-1, 1},*/
	{0, -1} /*{0, 0}*/, {0, 1},
	/*{1, -1},*/ {1, 0}, /*{1, 1},*/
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

type Tile struct {
	x, y int
}

func puzzle1(rows [][]byte) any {
	largest := 0
	tiles := norm(rows)
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			largest = max(largest, area(tiles[i], tiles[j]))
		}
	}
	return largest
}

func puzzle2(rows [][]byte) any {
	tiles, maxX, maxY, minX, minY := norm2(rows)
	grid := make([][]byte, maxX+2)
	for r := range grid {
		grid[r] = make([]byte, maxY+2)
	}
	tile := tiles[0]
	grid[tile.x][tile.y] = 'X'
	prevTile := tiles[len(tiles)-1]
	if prevTile.x == tile.x {
		start := min(prevTile.y, tile.y) + 1
		end := max(prevTile.y, tile.y)
		for start < end {
			grid[tile.x][start] = 'X'
			start++
		}
	}
	if prevTile.y == tile.y {
		start := min(prevTile.x, tile.x) + 1
		end := max(prevTile.x, tile.x)
		for start < end {
			grid[start][tile.y] = 'X'
			start++
		}
	}
	for i, tile := range tiles[1:] {
		grid[tile.x][tile.y] = 'X'
		prevTile := tiles[i]
		if prevTile.x == tile.x {
			start := min(prevTile.y, tile.y) + 1
			end := max(prevTile.y, tile.y)
			for start < end {
				grid[tile.x][start] = 'X'
				start++
			}
		}
		if prevTile.y == tile.y {
			start := min(prevTile.x, tile.x) + 1
			end := max(prevTile.x, tile.x)
			for start < end {
				grid[start][tile.y] = 'X'
				start++
			}
		}
	}
	fill(minX, minY, grid)
	largest := 0
	for i := 0; i < len(tiles); i++ {
		for j := i + 1; j < len(tiles); j++ {
			tmp := max(largest, area(tiles[i], tiles[j]))
			if tmp != largest && in(tiles[i], tiles[j], grid) {
				largest = tmp
			}
		}
	}
	return largest
}

func norm(rows [][]byte) []Tile {
	tiles := make([]Tile, len(rows))
	for i, row := range rows {
		vals := bytes.Split(row, []byte(","))
		x, err := strconv.Atoi(string(vals[0]))
		if err != nil {
			panic("x: " + err.Error())
		}
		y, err := strconv.Atoi(string(vals[1]))
		if err != nil {
			panic("y: " + err.Error())
		}
		tiles[i] = Tile{x, y}
	}
	return tiles
}
func printgrid(grid [][]byte) {
	out, err := os.OpenFile("./out2.txt", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}
	for r := range grid {
		for c := range grid[r] {
			if grid[r][c] != 0 {
				fmt.Fprint(out, string(grid[r][c]))
			} else {
				fmt.Fprint(out, ".")
			}
		}
		fmt.Fprintln(out)
		err := out.Sync()
		if err != nil {
			panic(err)
		}
	}
	err = out.Close()
	if err != nil {
		panic(err)
	}

}
func norm2(rows [][]byte) ([]Tile, int, int, int, int) {
	maxX, maxY := 0, 0
	minX, minY := math.MaxInt/2, math.MaxInt/2
	tiles := make([]Tile, len(rows))
	for i, row := range rows {
		vals := bytes.Split(row, []byte(","))
		x, err := strconv.Atoi(string(vals[0]))
		if err != nil {
			panic("x: " + err.Error())
		}
		y, err := strconv.Atoi(string(vals[1]))
		if err != nil {
			panic("y: " + err.Error())
		}
		x, y = x-1000, y-1000
		maxX = max(maxX, x)
		maxY = max(maxY, y)
		if x+y < minX+minY {
			minX, minY = x, y
		}
		tiles[i] = Tile{x, y}
	}
	return tiles, maxX, maxY, minX, minY
}
func area(a, b Tile) int {
	return (abs(a.x-b.x) + 1) * (abs(a.y-b.y) + 1)
}

func in(a, b Tile, grid [][]byte) bool {
	minX := min(a.x, b.x)
	maxX := max(a.x, b.x)
	minY := min(a.y, b.y)
	maxY := max(a.y, b.y)
	for i := minX; i < maxX; i++ {
		for j := minY; j < maxY; j++ {
			if grid[i][j] != 'X' {
				return false
			}
		}
	}
	return grid[a.x][b.y] == 'X' && grid[b.x][a.y] == 'X'
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// BFS fill
func fill(topLeftX, topLeftY int, grid [][]byte) {
	for grid[topLeftX][topLeftY] == 'X' {
		topLeftX++
		topLeftY++
	}

	grid[topLeftX][topLeftY] = 'X'
	queue := [][2]int{{topLeftX, topLeftY}}
	for len(queue) != 0 {
		n := len(queue)
		for range n {
			pnt := queue[0]
			queue = queue[1:]
			x, y := pnt[0], pnt[1]
			for _, move := range moves {
				if grid[move[0]+x][move[1]+y] == 0 {
					grid[move[0]+x][move[1]+y] = 'X'
					queue = append(queue, [2]int{move[0] + x, move[1] + y})
				}
			}
		}
	}
}
