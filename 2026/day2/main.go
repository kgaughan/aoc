package main

import (
	"fmt"
	"log"
	"os"
)

var roygbv = []byte{'r', 'o', 'y', 'g', 'b', 'v'}

func main() {
	program, err := os.ReadFile("day2/input.txt")
	if err != nil {
		log.Fatal(err)
	}

	distance := 0
	offset := 0
	for _, instruction := range program {
		// To skip newlines, &c.
		if instruction < 'a' || instruction > 'z' {
			continue
		}
		for {
			distance++
			offset++
			if offset >= len(roygbv) {
				offset = 0
			}
			if instruction == roygbv[offset] {
				break
			}
		}
	}
	fmt.Printf("Part 1: %v\n", distance)
}
