package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Part1() {
	file, err := os.Open("2016_day03_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	possibleTriangles := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(string(line))
		elts := strings.Fields(line)
		if len(elts) != 3 {
			panic("Invalid line")
		}

		e0, err := strconv.Atoi(elts[0])
		if err != nil {
			panic(err)
		}
		e1, err := strconv.Atoi(elts[1])
		if err != nil {
			panic(err)
		}
		e2, err := strconv.Atoi(elts[2])
		if err != nil {
			panic(err)
		}

		if e0+e1 > e2 && e1+e2 > e0 && e2+e0 > e1 {
			possibleTriangles++
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(possibleTriangles)
}

func Part2() {
	file, err := os.Open("2016_day03_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	possibleTriangles := 0

	firstLine := make([]int, 3)
	secondLine := make([]int, 3)
	thirdLine := make([]int, 3)

	lineCount := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(string(line))
		elts := strings.Fields(line)
		if len(elts) != 3 {
			panic("Invalid line")
		}

		switch lineCount % 3 {
		case 0:
			firstLine[0], _ = strconv.Atoi(elts[0])
			firstLine[1], _ = strconv.Atoi(elts[1])
			firstLine[2], _ = strconv.Atoi(elts[2])
		case 1:
			secondLine[0], _ = strconv.Atoi(elts[0])
			secondLine[1], _ = strconv.Atoi(elts[1])
			secondLine[2], _ = strconv.Atoi(elts[2])
		case 2:
			thirdLine[0], _ = strconv.Atoi(elts[0])
			thirdLine[1], _ = strconv.Atoi(elts[1])
			thirdLine[2], _ = strconv.Atoi(elts[2])
		}
		lineCount++

		if lineCount == 3 {
			for i := 0; i < 3; i++ {
				e0 := firstLine[i]
				e1 := secondLine[i]
				e2 := thirdLine[i]

				if e0+e1 > e2 && e1+e2 > e0 && e2+e0 > e1 {
					possibleTriangles++
				}
			}
			lineCount = 0
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(possibleTriangles)
}

func main() {
	Part1()
	println("---")
	Part2()

}
