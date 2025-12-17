package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Operand string

var (
	PLUS Operand = "+"
	MUL  Operand = "*"
)

var opDefault = map[Operand]int{
	PLUS: 0,
	MUL:  1,
}

type Problem struct {
	operand Operand
	numbers []int
}

func (p Problem) Solve() int {
	result := opDefault[p.operand]
	for _, val := range p.numbers {
		switch p.operand {
		case PLUS:
			result += val
		case MUL:
			result *= val
		default:
			return 0
		}
	}
	return result
}

func parseInput(path string) ([]Problem, error) {
	bytes, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var input [][]string
	for line := range strings.SplitSeq(string(bytes), "\n") {
		if line == "" {
			continue
		}
		var ln []string
		for record := range strings.SplitSeq(line, " ") {
			if record == "" {
				continue
			}
			ln = append(ln, record)
		}

		input = append(input, ln)
	}

	var nums [][]string
	for i := 0; i < len(input[0]); i++ {
		var line []string
		for j := 0; j < len(input); j++ {
			line = append(line, input[j][i])
		}
		nums = append(nums, line)
		fmt.Println(nums)
	}

	var problems []Problem
	for i := 0; i < len(nums); i++ {
		var numbers []int
		for j := 0; j < len(nums[i])-1; j++ {
			num, err := strconv.Atoi(nums[i][j])
			if err != nil {
				return nil, err
			}
			numbers = append(numbers, num)
		}
		problems = append(problems, Problem{numbers: numbers, operand: Operand(nums[i][len(nums[i])-1])})
	}

	return problems, nil

}

func main() {
	// path := "test.txt"
	path := "input.txt"
	problems, err := parseInput(path)
	if err != nil {
		log.Fatalf(err.Error())
		return
	}
	sum := 0
	for _, problem := range problems {
		sum += problem.Solve()
	}
	fmt.Println(sum)
}
