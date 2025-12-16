package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Range struct {
	Min, Max int
}

type Database struct {
	Ranges  []Range
	Numbers []int
}

func parseInput(bytes []byte) *Database {
	lines := strings.Split(string(bytes), "\n")
	lastIndex := 0
	var ranges []Range
	var numbers []int
	for lineNumber, line := range lines {
		if lineNumber <= len(lines)-1 && line == "" {
			lastIndex = lineNumber
			break
		}
		numRange := strings.Split(line, "-")

		Min, _ := strconv.Atoi(numRange[0])
		Max, _ := strconv.Atoi(numRange[1])

		ranges = append(ranges, Range{Min, Max})
	}

	for lineNumber, line := range lines[lastIndex+1:] {
		if lineNumber == len(lines[lastIndex+1:])-1 && line == "" {
			// This is the end, ignore
			continue
		}

		val, _ := strconv.Atoi(line)
		numbers = append(numbers, val)
	}
	return &Database{Ranges: ranges, Numbers: numbers}
}

func (db Database) CountFresh() int {
	counter := 0
	for _, num := range db.Numbers {
		isFresh := false
		for _, rng := range db.Ranges {
			if num >= rng.Min && num <= rng.Max {
				isFresh = true
				break
			}
		}
		if isFresh {
			counter++
		}
	}
	return counter
}

func main() {
	// path := "test.txt"
	path := "input.txt"
	bytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("ERR: %v", err)
		return
	}

	db := parseInput(bytes)

	fmt.Println(db.CountFresh())
}
