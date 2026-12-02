package main

import (
	"bytes"
	"cmp"
	"fmt"
	"log"
	"math"
	"slices"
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
	pnts := norm(rows)
	var dists []Dist
	for i := 0; i < len(pnts); i++ {
		for j := i + 1; j < len(pnts); j++ {
			pnt1 := pnts[i]
			pnt2 := pnts[j]
			dists = append(dists, Dist{
				val:     dist(pnt1, pnt2),
				pntIdx1: i,
				pntIdx2: j,
			})
		}
	}
	slices.SortFunc(dists, func(a, b Dist) int {
		ret := cmp.Compare(a.val, b.val)
		if ret == 0 {
			panic(fmt.Sprintf("same dist, %v, %v", a, b))
		}
		return ret
	})
	ranks := make([]int, len(pnts))
	roots := make([]int, len(pnts))
	for i := range roots {
		roots[i] = i
	}
	for i := 0; i < 1000 && i < len(dists); i++ {
		union(dists[i].pntIdx1, dists[i].pntIdx2, roots, ranks)
	}
	rootSize := make([]int, len(pnts))
	for i := range pnts {
		rootSize[root(i, roots)]++
	}
	slices.Sort(rootSize)

	return rootSize[len(rootSize)-1] * rootSize[len(rootSize)-2] * rootSize[len(rootSize)-3]
}

type Dist struct {
	val     float64
	pntIdx1 int
	pntIdx2 int
}

func puzzle2(rows [][]byte) any {
	pnts := norm(rows)
	var dists []Dist
	for i := 0; i < len(pnts); i++ {
		for j := i + 1; j < len(pnts); j++ {
			pnt1 := pnts[i]
			pnt2 := pnts[j]
			dists = append(dists, Dist{
				val:     dist(pnt1, pnt2),
				pntIdx1: i,
				pntIdx2: j,
			})
		}
	}
	slices.SortFunc(dists, func(a, b Dist) int {
		ret := cmp.Compare(a.val, b.val)
		if ret == 0 {
			panic(fmt.Sprintf("same dist, %v, %v", a, b))
		}
		return ret
	})
	ranks := make([]int, len(pnts))
	roots := make([]int, len(pnts))
	for i := range roots {
		roots[i] = i
	}
	unionCount := 0
	for i := 0; i < len(dists); i++ {
		if union(dists[i].pntIdx1, dists[i].pntIdx2, roots, ranks) {
			unionCount++
			if unionCount == len(pnts)-1 {
				return pnts[dists[i].pntIdx1].x * pnts[dists[i].pntIdx2].x
			}
		}

	}
	return -1
}

type Point struct {
	x, y, z float64
}

func dist(a, b Point) float64 {
	return math.Sqrt(math.Pow(a.x-b.x, 2) + math.Pow(a.y-b.y, 2) + math.Pow(a.z-b.z, 2))
}

func norm(rows [][]byte) []Point {
	pnts := make([]Point, len(rows))
	for i, row := range rows {
		vals := bytes.Split(row, []byte(","))
		x, err := strconv.ParseFloat(string(vals[0]), 64)
		if err != nil {
			panic("x: " + err.Error())
		}
		y, err := strconv.ParseFloat(string(vals[1]), 64)
		if err != nil {
			panic("y: " + err.Error())
		}
		z, err := strconv.ParseFloat(string(vals[2]), 64)
		if err != nil {
			panic("z: " + err.Error())
		}
		pnts[i] = Point{x, y, z}
	}
	return pnts
}

func union(x, y int, roots, ranks []int) bool {
	xRoot := root(x, roots)
	yRoot := root(y, roots)
	if xRoot == yRoot {
		return false
	}
	xRank := ranks[xRoot]
	yRank := ranks[yRoot]
	if xRank > yRank {
		roots[yRoot] = xRoot
	} else if yRank > xRank {
		roots[xRoot] = yRoot
	} else {
		roots[yRoot] = xRoot
		ranks[xRoot]++
	}
	return true
}

func root(x int, roots []int) int {
	if x == roots[x] {
		return x
	}
	r := root(roots[x], roots)
	roots[x] = r
	return r
}
