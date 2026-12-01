package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

type pair struct {
	key, val int
}

func main() {
	f, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	keys := make(map[int]int, 3000)
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if key, err := strconv.Atoi(line); err != nil {
			log.Fatalf("cannot parse %q: %v", line, err)
		} else if _, ok := keys[key]; ok {
			keys[key]++
		} else {
			keys[key] = 1
		}
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	pairs := make([]pair, 0, len(keys))
	for key, val := range keys {
		pairs = append(pairs, pair{key, val})
	}
	slices.SortFunc(pairs, func(a, b pair) int {
		return cmp.Compare(a.val, b.val)
	})
	smallest := pairs[0].key * pairs[1].key * pairs[2].key
	biggest := pairs[len(pairs)-1].key * pairs[len(pairs)-2].key * pairs[len(pairs)-3].key

	fmt.Printf("Part 1: %v; Part 2: %v\n", biggest, smallest)
}
