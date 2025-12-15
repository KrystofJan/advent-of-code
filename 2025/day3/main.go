package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getLargestIndex(buf string, minimumLength int) (int, error) {
	max := 0
	maxIndex := 0
	length := len(buf)
	for i := range length {
		value, err := strconv.Atoi(string(buf[i]))
		if err != nil {
			return 0, err
		}
		if value > max && i+minimumLength <= length {
			max = value
			maxIndex = i
		}
	}
	return maxIndex, nil
}

func main() {
	// path := "test_input.txt"
	path := "input.txt"
	content, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("ERROR: %v", err)
		return
	}
	lines := strings.Split(string(content), "\n")
	sum := 0
	codeSize := 12
	for _, line := range lines {
		if len(line) <= 0 {
			break
		}
		var code string
		maxIndex := -1
		current := line
		for i := range codeSize {
			current = current[maxIndex+1:]
			maxIndex, err = getLargestIndex(current, codeSize-i)
			code = fmt.Sprintf("%s%s", code, string(current[maxIndex]))
			if err != nil {
				fmt.Printf("ERROR: %v", err)
				return
			}
		}
		value, err := strconv.Atoi(code)
		if err != nil {
			fmt.Printf("ERROR: %v", err)
			return
		}
		fmt.Printf("Max:\t\t%d\n", value)
		sum += value
	}
	fmt.Printf("SUM: %d\n", sum)
}
