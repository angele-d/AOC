package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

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

type Interval struct {
	Min int64
	Max int64
}

const (
	minInt64 = -1 << 63
	maxInt64 = 1<<63 - 1
)

func OpOnInterval(i Interval, operation Operation) Interval {
	if operation.isPlus {
		return Interval{i.Min - operation.opNumber, i.Max - operation.opNumber}
	}
	return Interval{operation.opNumber - i.Max, operation.opNumber - i.Min}
}

func Intersection(a, b Interval) (Interval, bool) {
	result := Interval{max(a.Min, b.Min), min(a.Max, b.Max)}
	return result, result.Min <= result.Max
}

func NormalizeIntervals(values []Interval) []Interval {
	if len(values) == 0 {
		return nil
	}

	sort.Slice(values, func(i, j int) bool {
		return values[i].Min < values[j].Min
	})

	result := []Interval{values[0]}
	for _, current := range values[1:] {
		last := &result[len(result)-1]
		// Merge intervals
		adjacent := last.Max != maxInt64 && current.Min == last.Max+1
		if current.Min <= last.Max || adjacent {
			if current.Max > last.Max {
				last.Max = current.Max
			}
		} else {
			result = append(result, current)
		}
	}
	return result
}

func reverse(values []Interval, operation Operation) []Interval {
	var result []Interval

	for _, x := range values {
		if operation.hasIf { // If
			var falseDomain Interval
			var trueDomain Interval

			if operation.ifCondition { // >
				falseDomain = Interval{minInt64, operation.ifNumber}
				trueDomain = Interval{minInt64, maxInt64}
				if operation.ifNumber == maxInt64 {
					trueDomain.Min = maxInt64
					trueDomain.Max = minInt64
				} else {
					trueDomain.Min = operation.ifNumber + 1
				}
			} else { // <
				falseDomain = Interval{operation.ifNumber, maxInt64}
				trueDomain = Interval{minInt64, maxInt64}
				if operation.ifNumber == minInt64 {
					trueDomain.Min = maxInt64
					trueDomain.Max = minInt64
				} else {
					trueDomain.Max = operation.ifNumber - 1
				}
			}

			// False condition
			if part, ok := Intersection(x, falseDomain); ok {
				result = append(result, part)
			}
			// True condition
			if trueDomain.Min <= trueDomain.Max {
				previous := OpOnInterval(x, operation)
				if part, ok := Intersection(previous, trueDomain); ok {
					result = append(result, part)
				}
			}

		} else {
			result = append(result, OpOnInterval(x, operation))
		}
	}

	return NormalizeIntervals(result)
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

	values := []Interval{{2026, 2026}}
	for _, a := range slices.Backward(allOp) {
		values = reverse(values, a)

		if len(values) == 0 {
			break
		}
	}

	var nbID int64 = 0
	for _, i := range values {
		nbID += i.Max - i.Min + 1

	}
	fmt.Println(nbID)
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
