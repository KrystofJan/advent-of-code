package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func getLargestIndex(buf string) (int, error) {
	max := 0
	maxIndex := 0
	for i := range len(buf) {
		value, err := strconv.Atoi(string(buf[i]))
		if err != nil {
			return 0, err
		}
		if value > max {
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
		fmt.Println("ERROR: %v", err)
		return
	}
	lines := strings.Split(string(content), "\n")
	sum := 0
	for _, line := range lines {
		if len(line) <= 0 {
			break
		}
		maxIndex, err := getLargestIndex(line[:len(line)-1])
		if err != nil {
			fmt.Println("ERROR: %v", err)
			return
		}

		secondMaxIndex, err := getLargestIndex(line[maxIndex+1:])
		if err != nil {
			fmt.Println("ERROR: %v", err)
			return
		}

		value, err := strconv.Atoi(fmt.Sprintf("%s%s", string(line[maxIndex]), string(line[secondMaxIndex+maxIndex+1])))
		if err != nil {
			fmt.Println("ERROR: %v", err)
			return
		}
		fmt.Printf("Max: %d\n", value)
		sum += value
	}
	fmt.Printf("SUM: %d\n", sum)
}
