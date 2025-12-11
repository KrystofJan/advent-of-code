package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type IDRange struct {
	Min, Max int
}

type StringIdRange struct {
	Min, Max string
}

func NewIDRange(min, max int) *IDRange {
	return &IDRange{
		Min: min,
		Max: max,
	}
}

func NewIDRangeFromString(min, max string) (*IDRange, error) {
	rMin, err := strconv.Atoi(min)
	if err != nil {
		return nil, err
	}

	rMax, err := strconv.Atoi(max)
	if err != nil {
		return nil, err
	}

	return &IDRange{
		Min: rMin,
		Max: rMax,
	}, nil
}

func (record IDRange) FindDupes() ([]int, error) {
	var dupes []int
	for i := record.Min; i < record.Max; i++ {
		stringI := strconv.Itoa(i)

		maxLength := len(stringI) / 2

		if stringI[0:maxLength] == stringI[maxLength:] {
			dupes = append(dupes, i)
		}
	}

	return dupes, nil
}

func parseInput(path string) ([]IDRange, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var result []IDRange
	ranges := strings.TrimSuffix(string(bytes), "\n")
	for record := range strings.SplitSeq(ranges, ",") {
		recordRangeItems := strings.Split(record, "-")

		if len(recordRangeItems) <= 1 {
			continue
		}

		idRange, err := NewIDRangeFromString(
			recordRangeItems[0],
			recordRangeItems[1],
		)
		if err != nil {
			return nil, err
		}

		result = append(result, *idRange)
	}
	return result, nil
}

func sum(values []int) int {
	var result int
	for i := range len(values) {
		result += values[i]
	}
	return result
}

func findDupes(ranges []IDRange) int {
	var result int
	for _, record := range ranges {
		dupes, err := record.FindDupes()
		if err != nil {
			return 0
		}
		result += sum(dupes)
	}
	return result
}

func main() {
	ranges, err := parseInput("input.txt")
	if err != nil {
		fmt.Printf("err: %v\n", err)
		return
	}
	r := findDupes(ranges)
	fmt.Printf("r: %v\n", r)
}
