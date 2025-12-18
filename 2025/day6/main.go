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

	var input []string
	lines := strings.Split(string(bytes), "\n")
	for i := range len(lines) {
		line := lines[i]
		if line == "" {
			continue
		}
		input = append(input, lines[i])
	}

	var nums [][]string
	for i := 0; i < len(input[0]); i++ {
		var line []string
		for j := 0; j < len(input); j++ {
			line = append(line, string(input[j][i]))
		}
		nums = append(nums, line)
	}

	var parsedNums [][]string
	var values []string
	for i, row := range nums {
		if isBreak(row) {
			op := nums[i-len(values)][len(nums[i-len(values)])-1]
			parsedNums = append(parsedNums, append(values, op))
			values = nil
			continue
		}
		var number string
		for i := 0; i < len(row)-1; i++ {
			if row[i] == " " {
				continue
			}
			number = fmt.Sprintf("%s%s", number, row[i])
		}
		values = append(values, number)
	}

	op := nums[len(nums)-len(values)][len(nums[len(nums)-len(values)])-1]
	parsedNums = append(parsedNums, append(values, op))

	fmt.Printf("%v\n", parsedNums)

	var problems []Problem
	for i := 0; i < len(parsedNums); i++ {
		var numbers []int
		for j := 0; j < len(parsedNums[i])-1; j++ {
			num, err := strconv.Atoi(parsedNums[i][j])
			if err != nil {
				return nil, err
			}
			numbers = append(numbers, num)
		}
		problems = append(problems, Problem{numbers: numbers, operand: Operand(parsedNums[i][len(parsedNums[i])-1])})
	}

	return problems, nil
}

func isBreak(row []string) bool {
	for _, element := range row {
		if element != " " {
			return false
		}
	}
	return true
}

func main() {
	// path := "test.txt"
	path := "input.txt"
	problems, err := parseInput(path)
	if err != nil {
		log.Fatalf("%v", err)
		return
	}
	sum := 0
	for _, problem := range problems {
		sum += problem.Solve()
	}
	fmt.Println(sum)
}
