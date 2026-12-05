package main

import (
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

func parseString(elt string, calcul int) int {
	re := regexp.MustCompile(`[0-9]+`)
	if strings.Contains(elt, "oct") {
		if calcul == 0 {
			return 0
		}
		stringOctal := strconv.FormatInt(int64(calcul), 8)
		octal, _ := strconv.Atoi(stringOctal)
		return octal

	} else if strings.Contains(elt, "bksp") {
		calculStr := strconv.Itoa(calcul)
		if len(calculStr) > 0 {
			intStr, _ := strconv.Atoi(calculStr[:len(calculStr)-1])
			return intStr
		}
		return calcul
	} else if strings.Contains(elt, "/") {
		value := re.FindString(elt)
		valueInt, _ := strconv.Atoi(value)
		if valueInt != 0 {
			return calcul / valueInt
		} else {
			return 0
		}
	} else if strings.Contains(elt, "*") {
		value := re.FindString(elt)
		valueInt, _ := strconv.Atoi(value)
		return calcul * valueInt
	} else if strings.Contains(elt, "->") {
		values := re.FindAllString(elt, -1)
		calculStr := strconv.Itoa(calcul)
		newStr := ""
		for _, number := range calculStr {
			if string(number) == values[0] {
				newStr += values[1]
			} else {
				newStr += string(number)
			}
		}
		newInt, _ := strconv.Atoi(newStr)
		return newInt
	} else {
		value := re.FindString(elt)
		calculStr := strconv.Itoa(calcul)
		calculStr += value
		calculInt, _ := strconv.Atoi(calculStr)
		return calculInt
	}
}

func Part1(data []byte) {
	dataStr := strings.TrimSpace(string(data))

	instrs := strings.Fields(dataStr)

	sum := 0
	alreadyVisited := make([]int, 0)

	for i := range len(instrs) {
		calci := parseString(instrs[i], 0)
		if !slices.Contains(alreadyVisited, calci) {
			sum += calci
			alreadyVisited = append(alreadyVisited, calci)
		}
		if calci == 0 {
			continue
		}
		for j := range len(instrs) {
			calcj := parseString(instrs[j], calci)
			if !slices.Contains(alreadyVisited, calcj) {
				sum += calcj
				alreadyVisited = append(alreadyVisited, calcj)
			}
			for k := range len(instrs) {
				calck := parseString(instrs[k], calcj)
				if !slices.Contains(alreadyVisited, calck) {
					sum += calck
					alreadyVisited = append(alreadyVisited, calck)
				}
			}
		}
	}
	fmt.Println(sum)
}

// -----------------------------------------------------------

func Recursive(instrs []string, calcul int, alreadyVisited []int, loopNb int) (int, []int) {
	sum := 0
	for i := range len(instrs) {
		newCalc := parseString(instrs[i], calcul)
		if newCalc >= 10000 {
			continue
		}
		if slices.Contains(alreadyVisited, newCalc) {
			continue
		}
		sum += newCalc
		alreadyVisited = append(alreadyVisited, newCalc)

		rec, newvisited := Recursive(instrs, newCalc, alreadyVisited, loopNb+1)
		alreadyVisited = newvisited
		sum += rec
	}
	return sum, alreadyVisited
}

func Part2(data []byte) {
	dataStr := strings.TrimSpace(string(data))

	instrs := strings.Fields(dataStr)

	sum := 0
	alreadyVisited := make([]int, 0)

	for i := range len(instrs) {
		calci := parseString(instrs[i], 0)
		if !slices.Contains(alreadyVisited, calci) {
			sum += calci
			alreadyVisited = append(alreadyVisited, calci)
		}
		if calci == 0 {
			continue
		}
		rec, visited := Recursive(instrs, calci, alreadyVisited, 1)
		alreadyVisited = visited
		sum += rec
	}

	fmt.Println(sum)
}

func BetterRecursive(instrs []string, calcul int, visited map[int]bool, sum *int) {
	for i := range len(instrs) {
		newCalc := parseString(instrs[i], calcul)
		if newCalc > 9999 {
			continue
		}
		if visited[newCalc] {
			continue
		}
		visited[newCalc] = true
		*sum += newCalc
		BetterRecursive(instrs, newCalc, visited, sum)
	}
}

func BetterPart2(data []byte) {
	dataStr := strings.TrimSpace(string(data))
	instrs := strings.Fields(dataStr)

	sum := 0
	visited := make(map[int]bool)

	visited[0] = true

	BetterRecursive(instrs, 0, visited, &sum)

	fmt.Println(sum)
}

func main() {
	data, _ := os.ReadFile(os.Args[1])

	Part1(data)
	Part2(data)
	//BetterPart2(data)

}
