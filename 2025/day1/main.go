package main

import (
	"fmt"
	"io"
	"math"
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

	var stepsToZero int
	if movement.direction == Left {
		stepsToZero = dial.currentNumber
	} else {
		stepsToZero = 100 - dial.currentNumber
	}

	startingPos := dial.currentNumber
	dial.currentNumber += (movement.count * directionMultiplier)
	dial.currentNumber = ((dial.currentNumber % 100) + 100) % 100

	fmt.Printf("stepsToZero: %v\n", stepsToZero)
	fmt.Printf("movement: %v\n", movement.count)
	fmt.Printf("startingPos: %v\n", startingPos)
	fmt.Printf("current: %v\n", dial.currentNumber)

	if movement.count > stepsToZero {
		return int(math.Abs(float64((movement.count*directionMultiplier)+startingPos) / 100.0))
	}
	return 0
}

func main() {
	dial := &Dial{currentNumber: 50}

	inputs, err := parseInput("input.txt")
	// inputs, err := parseInput("test.txt")
	if err != nil {
		fmt.Printf("%v\n", err)
		return
	}

	counter := 0
	for _, movement := range inputs {
		rotations := dial.move(movement)
		fmt.Printf("rotations: %v\n\n", rotations)
		if dial.currentNumber == 0 {
			counter++
		}
		counter += rotations
	}
	fmt.Print(counter)
}
