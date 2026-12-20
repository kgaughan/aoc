package main

import (
	"fmt"
	"log"

	"github.com/kgaughan/aoc/2026/common"
)

const tree = '#'

type point struct{ x, y int }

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

	collected := make([]point, 0, 2000)
	for x := 0; x < width; x++ {
		for y := 0; y < height; y++ {
			if grid[y][x] == tree {
				collected = append(collected, point{x, y})
			}
		}
	}

	part2 := 0
	for i := 0; i < len(collected)-1; i++ {
		p0 := collected[i]
		for j := i + 1; j < len(collected); j++ {
			p1 := collected[j]
			if p0.x <= p1.x && p0.y < p1.y {
				p2 := point{p1.x - (p1.y - p0.y), p1.y + (p1.x - p0.x)}
				p3 := point{p0.x - (p1.y - p0.y), p0.y + (p1.x - p0.x)}
				points := []point{p0, p1, p2, p3}
				if isValidSquare(points, grid) {
					part2++
				}
			}
		}
	}
	fmt.Printf("Part 2: %v\n", part2)
}

func isValidSquare(ps []point, grid [][]byte) bool {
	width := len(grid[0])
	height := len(grid)
	for _, p := range ps {
		if p.x < 0 || p.x >= width || p.y < 0 || p.y >= height || grid[p.y][p.x] != tree {
			return false
		}
	}
	return true
}
