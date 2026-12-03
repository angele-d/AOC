package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func Part1(file *os.File) {
	scanner := bufio.NewScanner(file)

	grid := [][]rune{}

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		grid = append(grid, []rune(line))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	squares := 0

	for x, line := range grid {
		for y, char := range line {
			if char == '#' {
				i, j := x+1, y+1
				for i < len(grid) && j < len(line) {
					if grid[x][j] == '#' && grid[i][y] == '#' {
						if grid[i][j] == '#' {
							squares++
						}
					}
					i++
					j++
				}
			}
		}
	}

	fmt.Println(squares)

}

func Part2(file *os.File) {
	scanner := bufio.NewScanner(file)

	grid := [][]rune{}

	for scanner.Scan() {
		line := scanner.Text()
		strings.TrimSpace(line)
		grid = append(grid, []rune(line))
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	squares := 0

	for x, line := range grid {
		for y := range line {
			rotating := 0
			for x+rotating < len(grid) && y+rotating < len(line) {
				if grid[x][y+rotating] == '#' {
					i, j := x+1, y+1
					for i < len(grid) && j < len(line) {
						if grid[x+rotating][j] == '#' && i-rotating > x && grid[i-rotating][y] == '#' {
							if grid[i][j-rotating] == '#' {
								squares++
							}
						}
						i++
						j++
					}
				}
				rotating++
			}
		}
	}
	fmt.Println(squares)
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
