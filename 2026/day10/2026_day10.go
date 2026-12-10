package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Point struct {
	X int
	Y int
}

var directions = []Point{
	{X: -1, Y: 0}, // Up
	{X: 1, Y: 0},  // Down
	{X: 0, Y: -1}, // Left
	{X: 0, Y: 1},  // Right
}

func PrintGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

func GetRune(grid [][]rune, x, y int) (rune, bool) {
	if x < 0 || x >= len(grid) {
		return 0, false
	}
	if y < 0 || y >= len(grid[x]) {
		return 0, false
	}
	return grid[x][y], true
}

func BFS(grid [][]rune, xStart, yStart int, end rune) (int, Point) {
	// Map: key = node, value = distance from start
	distances := make(map[Point]int)
	for i := range grid {
		for j := range grid[i] {
			distances[Point{i, j}] = -1
		}
	}

	queue := []Point{{xStart, yStart}}
	distances[Point{xStart, yStart}] = 0
	var pointToFind Point

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, dir := range directions {
			next := Point{X: current.X + dir.X, Y: current.Y + dir.Y}
			if elt, exists := GetRune(grid, next.X, next.Y); exists {
				if elt == '.' || elt == end {
					if distances[next] == -1 || distances[next] > distances[current]+1 {
						distances[next] = distances[current] + 1
						queue = append(queue, next)
					}
					if elt == end {
						pointToFind = next
					}
				}

			}
		}
	}

	return distances[pointToFind], pointToFind
}

func Part1(file *os.File) map[int][]Point {

	allGrids := make(map[int][][]rune)

	scanner := bufio.NewScanner(file)
	grid := [][]rune{}
	gridNb := 0

	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			allGrids[gridNb] = grid
			gridNb++
			grid = [][]rune{}
		} else {
			grid = append(grid, []rune(line))
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	allGrids[gridNb] = grid
	gridNb++
	grid = [][]rune{}

	result := 1
	allSPoints := make(map[int][]Point)

	for i, grid := range allGrids {
		fewestInstructions := 0
		var correspondingS []Point
		for i := range grid {
			for j := range grid[i] {
				if grid[i][j] == '@' {
					// Find S in min instructions
					distS, pointS := BFS(grid, i, j, 'S')
					correspondingS = append(correspondingS, pointS)
					fewestInstructions += distS
				}
			}
		}
		result = result * fewestInstructions
		allSPoints[i] = correspondingS
	}

	fmt.Println(result)
	return allSPoints
}

type distOfRobots struct {
	robots []Point
	dist   int
}

func stateKey(points []Point) string {
	return fmt.Sprint(points)
}

func BFSPart2(grid [][]rune, robotPoints []Point, sPoints []Point) int {
	// Map: key = node, value = distance from start

	queue := []distOfRobots{{robotPoints, 0}}
	visited := make(map[string]bool)
	visited[stateKey(robotPoints)] = true
	distances := make(map[string]int)
	distances[stateKey(robotPoints)] = 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, dir := range directions {
			var possibleNext []Point
			isDifferent := false
			for _, point := range current.robots {
				next := Point{X: point.X + dir.X, Y: point.Y + dir.Y}
				if elt, exists := GetRune(grid, next.X, next.Y); exists {
					if elt == '.' || elt == 'S' || elt == '@' {
						possibleNext = append(possibleNext, next)
						isDifferent = true
					} else {
						possibleNext = append(possibleNext, point)
					}
				} else {
					possibleNext = append(possibleNext, point)
				}
			}
			if isDifferent {
				if !visited[stateKey(possibleNext)] || distances[stateKey(possibleNext)] > current.dist+1 {
					distances[stateKey(possibleNext)] = current.dist + 1
					visited[stateKey(possibleNext)] = true
					queue = append(queue, distOfRobots{possibleNext, current.dist + 1})
				}
			}
			if slices.Equal(possibleNext, sPoints) {
				return current.dist + 1
			}

		}
	}

	return -1
}

func Part2(file *os.File, allSPoints map[int][]Point) {

	allGrids := make(map[int][][]rune)
	allRobotsInGrid := make(map[int][]Point)

	scanner := bufio.NewScanner(file)
	grid := [][]rune{}
	gridNb := 0

	nbLines := 0
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			allGrids[gridNb] = grid
			gridNb++
			grid = [][]rune{}
			nbLines = 0
		} else {
			grid = append(grid, []rune(line))
			for j := range line {
				if line[j] == '@' {
					allRobotsInGrid[gridNb] = append(allRobotsInGrid[gridNb], Point{nbLines, j})
				}
			}
			nbLines++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	allGrids[gridNb] = grid
	gridNb++
	grid = [][]rune{}

	fmt.Println(allRobotsInGrid)
	fmt.Println(allSPoints)

	result := 1

	for i, robots := range allRobotsInGrid {
		PrintGrid(allGrids[i])
		fmt.Printf("Search grid with")
		fmt.Println(robots, allSPoints[i])
		fewestInstructions := BFSPart2(allGrids[i], robots, allSPoints[i])
		fmt.Printf("  Add %d\n", fewestInstructions)
		result = result * fewestInstructions
	}

	fmt.Println(result)

}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	allSPoints := Part1(file)

	filepart2, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer filepart2.Close()

	Part2(filepart2, allSPoints)

}
