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
