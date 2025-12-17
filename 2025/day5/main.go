package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	. "github.com/KrystofJan/advent-of-code/2025/day5/ranges"
)

type Database struct {
	Ranges  Ranges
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

		ranges = append(ranges, Range{Min: Min, Max: Max})
	}

	for lineNumber, line := range lines[lastIndex+1:] {
		if lineNumber == len(lines[lastIndex+1:])-1 && line == "" {
			continue
		}

		val, _ := strconv.Atoi(line)
		numbers = append(numbers, val)
	}
	return &Database{Ranges: ranges, Numbers: numbers}
}

func main() {
	path := "test.txt"
	// path := "input.txt"
	bytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("ERR: %v", err)
		return
	}
	db := parseInput(bytes)
	var newCols Ranges
	for cols := db.Ranges.FindCollisions(); len(cols) > 0; cols = newCols.FindCollisions() {
		fmt.Println("\nLooking for collisions in collisions")
		if newCols.Eq(cols) {
			break
		}
		newCols = cols
	}
	fmt.Println(newCols.CountFreshPossibilities())
}
