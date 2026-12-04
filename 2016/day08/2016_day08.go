package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func deepCopyRune(grid [][]rune) [][]rune {
	newGrid := make([][]rune, len(grid))

	for i := range grid {
		newGrid[i] = make([]rune, len(grid[i]))
		copy(newGrid[i], grid[i])
	}

	return newGrid
}

func Part1(file *os.File) {

	nbrow := 6
	nbcol := 50

	grid := make([][]rune, nbrow)
	for i := range grid {
		grid[i] = make([]rune, nbcol)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		re := regexp.MustCompile(`[0-9]+`)
		value := re.FindAllString(line, -1)
		val0, _ := strconv.Atoi(value[0])
		val1, _ := strconv.Atoi(value[1])
		if strings.Contains(line, "rect") {
			//fmt.Printf("rect: %s\n", value)
			for i := range val1 {
				for j := range val0 {
					grid[i][j] = 1
				}
			}
		} else if strings.Contains(line, "row") {
			//fmt.Printf("row: %s\n", value)
			copyGrid := deepCopyRune(grid)
			for j := range nbcol {
				if grid[val0][j] == 1 {
					copyGrid[val0][(j+val1)%nbcol] = 1
				} else {
					copyGrid[val0][(j+val1)%nbcol] = 0
				}
			}
			grid = copyGrid
		} else if strings.Contains(line, "column") {
			//fmt.Printf("col: %s\n", value)
			copyGrid := deepCopyRune(grid)
			for i := range nbrow {
				if grid[i][val0] == 1 {
					copyGrid[(i+val1)%nbrow][val0] = 1
				} else {
					copyGrid[(i+val1)%nbrow][val0] = 0
				}
			}
			grid = copyGrid
		}
		//fmt.Println(grid)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	nbPixelsLit := 0
	for i := range nbrow {
		for j := range nbcol {
			if grid[i][j] == 1 {
				nbPixelsLit++
			}
		}
	}
	fmt.Println(nbPixelsLit)

	for i := range nbrow {
		for j := range nbcol {
			fmt.Printf("%d", grid[i][j])
		}
		fmt.Printf("\n")
	}

}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	Part1(file) //all in one

}
