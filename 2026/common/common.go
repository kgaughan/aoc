package common

import (
	"bufio"
	"os"
)

func ReadLines(path string, cb func(line string)) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		cb(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return nil
}

func ReadGrid(path string) ([][]byte, error) {
	grid := make([][]byte, 0, 200)
	err := ReadLines(path, func(line string) {
		grid = append(grid, []byte(line))
	})
	return grid, err
}
