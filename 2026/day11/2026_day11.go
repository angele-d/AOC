package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func PrintGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

func Part1(file *os.File) {

	scanner := bufio.NewScanner(file)

	re := regexp.MustCompile("-*[0-9]+")

	var acc int64 = 2026

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		allNumbers := re.FindAllString(line, -1)
		modifToAcc, _ := strconv.ParseInt(allNumbers[0], 10, 64)
		operation := strings.Contains(line, "+")
		if strings.Contains(line, "if") {
			ifCond, _ := strconv.ParseInt(allNumbers[1], 10, 64)
			if strings.Contains(line, ">") {
				if acc > ifCond {
					if operation {
						acc += modifToAcc
					} else {
						acc = modifToAcc - acc
					}
				}
			} else if strings.Contains(line, "<") {
				if acc < ifCond {
					if operation {
						acc += modifToAcc
					} else {
						acc = modifToAcc - acc
					}
				}
			}
		} else {
			if operation {
				acc += modifToAcc
			} else {
				acc = modifToAcc - acc
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(acc)
}

type Operation struct {
	isPlus      bool
	opNumber    int64
	hasIf       bool
	ifCondition bool // > = true, < = false
	ifNumber    int64
}

func tryCondition(x int64, op Operation) bool {
	if op.ifCondition { // >
		return x > op.ifNumber
	} else {
		return x < op.ifNumber
	}
}

func reverse(values map[int64]bool, operation Operation) map[int64]bool {
	result := make(map[int64]bool)

	for x := range values {
		if operation.hasIf { // If
			if !tryCondition(x, operation) {
				result[x] = true
			}

			var newX int64
			if operation.isPlus {
				newX = x - operation.opNumber
			} else {
				newX = operation.opNumber - x
			}
			if tryCondition(newX, operation) {
				result[newX] = true
			}

		} else {
			if operation.isPlus {
				result[x-operation.opNumber] = true
			} else {
				result[operation.opNumber-x] = true
			}
		}
	}
	return result
}

func Part2(file *os.File) {

	scanner := bufio.NewScanner(file)

	re := regexp.MustCompile("-*[0-9]+")

	allOp := []Operation{}

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		allNumbers := re.FindAllString(line, -1)
		modifToAcc, _ := strconv.ParseInt(allNumbers[0], 10, 64)
		operation := strings.Contains(line, "+")

		if hasIf := strings.Contains(line, "if"); hasIf {
			ifCond, _ := strconv.ParseInt(allNumbers[1], 10, 64)
			allOp = append(allOp, Operation{operation, modifToAcc, hasIf, strings.Contains(line, ">"), ifCond})
		} else {
			allOp = append(allOp, Operation{operation, modifToAcc, false, false, 0})
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	values := map[int64]bool{2026: true}

	for _, a := range slices.Backward(allOp) {
		values = reverse(values, a)
	}

	fmt.Println(values)
	fmt.Println(len(values))

}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	Part1(file)

	filepart2, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer filepart2.Close()

	Part2(filepart2)

}
