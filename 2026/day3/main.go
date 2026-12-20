package main

import (
	"fmt"
	"log"

	"github.com/kgaughan/aoc/2026/common"
)

const tree = '#'

func main() {
	grid, err := common.ReadGrid("day3/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	width := len(grid[0])
	height := len(grid)

	part1 := 0
	// For part 1, scan from the top left to the bottom right, less one. Look
	// for a tree along the diagonal, then two matching trees along the
	// horizontal and vertical lines.
	for x0 := 0; x0 < width-1; x0++ {
		for y0 := 0; y0 < height-1; y0++ {
			if grid[y0][x0] == tree {
				for offset := 1; offset+x0 < width && offset+y0 < height; offset++ {
					x1, y1 := x0+offset, y0+offset
					if grid[y1][x1] == tree && grid[y1][x0] == tree && grid[y0][x1] == tree {
						part1++
					}
				}
			}
		}
	}
	fmt.Printf("Part 1: %v\n", part1)
}
