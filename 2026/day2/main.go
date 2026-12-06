package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
)

var roygbv = []byte{'r', 'o', 'y', 'g', 'b', 'v'}
var stretched = []byte{'r', 'v', 'b', 'g', 'y', 'o'}

func main() {
	program, err := os.ReadFile("day2/input.txt")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Part 1: %v\n", travel(program))
	fmt.Printf("Part 2: %+v %v\n", recombobulate(travel(changed)))
}

func travel(program []byte) int {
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
	return distance
}

func recombobulate(program []byte) []byte {
	counters := map[byte]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	for _, instruction := range program {
		counters[instruction]++
	}
	unpacked := bytes.Buffer{}
	for _, colour := range stretched {
		for range counters[colour] {
			unpacked.WriteByte(colour)
		}
	}
	return unpacked.Bytes()
}
