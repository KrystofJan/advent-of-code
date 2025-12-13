package main

import (
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

type Direction string

const (
	Left  Direction = "L"
	Right Direction = "R"
)

type Movement struct {
	direction Direction
	count     int
}

func parseInput(path string) ([]Movement, error) {
	var result []Movement
	bytes, err := os.ReadFile(path)
	if err != nil || err == io.EOF {
		return []Movement{}, err
	}
	for line := range strings.SplitSeq(string(bytes), "\n") {
		if len(line) <= 0 {
			continue
		}
		dir := Direction(string(line[0]))
		count, err := strconv.Atoi(line[1:])
		if err != nil {
			return []Movement{}, err
		}
		result = append(result, Movement{direction: dir, count: count})
	}
	return result, nil
}

type Dial struct {
	currentNumber int
}

func (dial *Dial) move(movement Movement) int {
	var directionMultiplier int
	if movement.direction == Left {
		directionMultiplier = -1
	} else {
		directionMultiplier = 1
	}

	diledZeroCount := 0
	for range movement.count {
		dial.currentNumber += directionMultiplier
		dial.currentNumber = ((dial.currentNumber % 100) + 100) % 100
		if dial.currentNumber == 0 {
			diledZeroCount++
		}
	}
	return diledZeroCount
}

func main() {
	dial := &Dial{currentNumber: 50}

	inputs, err := parseInput("input.txt")
	if err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	counter := 0
	for _, movement := range inputs {
		rotations := dial.move(movement)
		counter += rotations
		fmt.Printf("movement: %v%v - %d (%d)\n", movement.direction, movement.count, rotations, dial.currentNumber)
	}
	fmt.Print(counter)
}
