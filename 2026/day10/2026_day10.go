package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"slices"
	"strconv"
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

func stateKey(points []Point) string {
	var b strings.Builder

	for _, p := range points {
		b.WriteString(strconv.Itoa(p.X))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.Y))
		b.WriteByte(';')
	}
	return b.String()
}

type AStarNode struct {
	robots []Point
	dist   int
	h      int
	key    string
}

type PriorityQueue []AStarNode

func (pq PriorityQueue) Len() int {
	return len(pq)
}
func (pq PriorityQueue) Less(i, j int) bool {
	fi := pq[i].dist + pq[i].h
	fj := pq[j].dist + pq[j].h
	if fi == fj {
		return pq[i].h < pq[j].h
	}
	return fi < fj
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(AStarNode))
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func heuristic(robots []Point, distances [][][]int) int {
	maxDist := 0
	for i, robot := range robots {
		dist := distances[i][robot.X][robot.Y]
		if dist == -1 {
			return -1
		}
		if dist > maxDist {
			maxDist = dist
		}
	}
	return maxDist
}

func calculateDistances(grid [][]rune, start Point) [][]int {
	distances := make([][]int, len(grid))
	for i := range grid {
		distances[i] = make([]int, len(grid[i]))
		for j := range distances[i] {
			distances[i][j] = -1
		}
	}
	queue := []Point{start}
	distances[start.X][start.Y] = 0
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, dir := range directions {
			next := Point{current.X + dir.X, current.Y + dir.Y}
			elt, exists := GetRune(grid, next.X, next.Y)
			if !exists || (elt != '.' && elt != 'S' && elt != '@') {
				continue
			}
			if distances[next.X][next.Y] != -1 {
				continue
			}
			distances[next.X][next.Y] = distances[current.X][current.Y] + 1
			queue = append(queue, next)
		}
	}
	return distances
}

func AStar(grid [][]rune, robotPoints []Point, sPoints []Point) int {
	// Already at destination
	if slices.Equal(robotPoints, sPoints) {
		return 0
	}

	// Precompute distances for each robot
	distances := make([][][]int, len(sPoints))
	for i, target := range sPoints {
		distances[i] = calculateDistances(grid, target)
	}
	// Initial heuristic
	initialH := heuristic(robotPoints, distances)
	if initialH == -1 {
		return -1
	}

	// Initialize priority queue
	pq := &PriorityQueue{}
	heap.Init(pq)
	initialKey := stateKey(robotPoints)
	heap.Push(pq, AStarNode{robots: robotPoints, dist: 0, h: initialH, key: initialKey})

	// Best known distance for each state
	visited := make(map[string]int)
	visited[initialKey] = 0

	for pq.Len() > 0 {
		current := heap.Pop(pq).(AStarNode)

		// Ignore outdated entries
		if best, exists := visited[current.key]; !exists || best != current.dist {
			continue
		}
		// Goal reached
		if slices.Equal(current.robots, sPoints) {
			return current.dist
		}

		// Explore all possible directions
		for _, dir := range directions {
			possibleNext := make([]Point, 0, len(current.robots))
			isDifferent := false
			for _, point := range current.robots {
				next := Point{point.X + dir.X, point.Y + dir.Y}
				elt, exists := GetRune(grid, next.X, next.Y)
				if exists && (elt == '.' || elt == 'S' || elt == '@') {
					possibleNext = append(possibleNext, next)
					isDifferent = true
				} else {
					possibleNext = append(possibleNext, point)
				}
			}
			// No robot moved
			if !isDifferent {
				continue
			}
			key := stateKey(possibleNext)
			newDist := current.dist + 1
			// Ignore states already reached with a better cost
			if oldDist, exists := visited[key]; exists && oldDist <= newDist {
				continue
			}
			// Calculate heuristic
			h := heuristic(possibleNext, distances)
			if h == -1 {
				continue
			}
			visited[key] = newDist

			heap.Push(pq, AStarNode{robots: possibleNext, dist: newDist, h: h, key: key})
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

	result := 1
	for i, robots := range allRobotsInGrid {
		fewestInstructions := AStar(allGrids[i], robots, allSPoints[i])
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
