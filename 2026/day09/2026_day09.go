package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"strings"
)

//

type CellEntry struct {
	X       int
	Y       int
	Size    int
	Version int
}
type CellHeap []CellEntry

func (h CellHeap) Len() int {
	return len(h)
}
func (h CellHeap) Less(i, j int) bool {
	return h[i].Size < h[j].Size
}
func (h CellHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
}
func (h *CellHeap) Push(value any) {
	*h = append(*h, value.(CellEntry))
}
func (h *CellHeap) Pop() any {
	old := *h
	n := len(old)
	value := old[n-1]
	*h = old[:n-1]
	return value
}

//

type SolverState struct {
	Heap     CellHeap
	Versions [][]int
}

func PrintGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

type Point struct {
	X int
	Y int
}

var candidates = []rune{'|', '-', 'F', 'L', 'J', '7'}
var directions = []Point{
	{-1, 0}, // Up
	{1, 0},  // Down
	{0, -1}, // Left
	{0, 1},  // Right
}

func HasConnection(r rune, dx, dy int) bool {
	switch r {
	case '|':
		return dx != 0
	case '-':
		return dy != 0
	case 'F':
		return (dx == 1 && dy == 0) || (dx == 0 && dy == 1)
	case '7':
		return (dx == 1 && dy == 0) || (dx == 0 && dy == -1)
	case 'L':
		return (dx == -1 && dy == 0) || (dx == 0 && dy == 1)
	case 'J':
		return (dx == -1 && dy == 0) || (dx == 0 && dy == -1)
	}
	return false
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

func FindConnections(grid [][]rune) {
	rows := len(grid)
	if rows == 0 {
		return
	}

	// Each case has a list of possible forms
	domains := make([][][]rune, rows)

	for x := range rows {
		domains[x] = make([][]rune, len(grid[x]))
		for y, r := range grid[x] {
			switch r {
			case '.':
				// Append all candidates
				domains[x][y] = append([]rune(nil), candidates...)
			case '#':
				// No possible connexion
			default:
				// Already known trace
				domains[x][y] = []rune{r}
			}
		}
	}

	changed := true

	for changed {
		changed = false

		for x := range rows {
			for y := range len(grid[x]) {
				if grid[x][y] == '#' {
					continue
				}

				currentDomain := domains[x][y]
				remaining := make([]rune, 0, len(currentDomain))

				for _, candidate := range currentDomain {
					valid := true

					for _, dir := range directions {
						nx := x + dir.X
						ny := y + dir.Y

						connects := HasConnection(candidate, dir.X, dir.Y)

						// Out of the grid
						if nx < 0 || nx >= rows || ny < 0 || ny >= len(grid[nx]) {
							if connects {
								valid = false
								break
							}
							continue
						}

						// # -> No connexion
						if grid[nx][ny] == '#' {
							if connects {
								valid = false
								break
							}
							continue
						}

						// Need at least 1 compatible neighbor
						compatible := false

						for _, neighbor := range domains[nx][ny] {
							neighborConnects := HasConnection(neighbor, -dir.X, -dir.Y)
							if connects == neighborConnects {
								compatible = true
								break
							}
						}

						if !compatible {
							valid = false
							break
						}
					}

					if valid {
						remaining = append(remaining, candidate)
					}
				}

				if len(remaining) != len(currentDomain) {
					domains[x][y] = remaining
					changed = true
				}
			}
		}
	}

	// Replace only cases which form is certain
	for x := range rows {
		for y := range len(grid[x]) {
			if grid[x][y] == '.' && len(domains[x][y]) == 1 {
				grid[x][y] = domains[x][y][0]
			}
		}
	}
}

func Part1(file *os.File) {

	grid := [][]rune{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		grid = append(grid, []rune(line))

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	FindConnections(grid)

	costs := map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

	totalCost := 0

	for x, row := range grid {
		for y, r := range row {
			if baseCost, ok := costs[r]; ok {
				positionFactor := 1 + x + 1000*y
				totalCost += baseCost * positionFactor
			}
		}
	}

	fmt.Println(totalCost)
}

func IsSingleLoop(grid [][]rune) bool {
	rows := len(grid)

	totalTilesToLoop := 0
	visited := make([][]bool, rows)
	for x := range grid {
		visited[x] = make([]bool, len(grid[x]))
		for _, r := range grid[x] {
			if r != '#' {
				totalTilesToLoop++
			}
		}
	}

	// Find the first case != '#'
	startX, startY := -1, -1
	for x := range grid {
		for y, r := range grid[x] {
			if r != '#' {
				startX, startY = x, y
				break
			}
		}
		if startX != -1 {
			break
		}
	}
	if startX == -1 {
		return false
	}

	// Loop search
	queue := []Point{{X: startX, Y: startY}}
	visited[startX][startY] = true
	count := 0

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		count++

		currentRune := grid[current.X][current.Y]

		// Find the next case
		for _, dir := range directions {
			if !HasConnection(currentRune, dir.X, dir.Y) {
				continue
			}
			nx := current.X + dir.X
			ny := current.Y + dir.Y

			// Out of the grid
			if nx < 0 || nx >= rows || ny < 0 || ny >= len(grid[nx]) {
				return false
			}

			neighbor := grid[nx][ny]
			// Cannot be '#'
			if neighbor == '#' {
				return false
			}

			// Check the neighbor connection
			if !HasConnection(neighbor, -dir.X, -dir.Y) {
				return false
			}

			if !visited[nx][ny] {
				visited[nx][ny] = true
				queue = append(queue, Point{X: nx, Y: ny})
			}
		}
	}

	// Check that we have visited all the cases
	return count == totalTilesToLoop
}

func FilterDomain(grid [][]rune, domains [][][]rune, x, y int) ([]rune, bool) {
	remaining := make([]rune, 0, len(domains[x][y]))

	for _, candidate := range domains[x][y] {
		valid := true

		for _, dir := range directions {
			nx := x + dir.X
			ny := y + dir.Y

			connects := HasConnection(candidate, dir.X, dir.Y)

			// Out of the grid
			if nx < 0 || nx >= len(grid) || ny < 0 || ny >= len(grid[nx]) {
				if connects {
					valid = false
					break
				}
				continue
			}

			// # -> No connexion
			if grid[nx][ny] == '#' {
				if connects {
					valid = false
					break
				}
				continue
			}

			// Need at least 1 compatible neighbor
			compatible := false

			for _, neighbor := range domains[nx][ny] {
				neighborConnects := HasConnection(neighbor, -dir.X, -dir.Y)
				if connects == neighborConnects {
					compatible = true
					break
				}
			}

			if !compatible {
				valid = false
				break
			}
		}

		if valid {
			remaining = append(remaining, candidate)
		}
	}
	return remaining, len(remaining) > 0
}

func SetDomain(
	domains [][][]rune,
	state *SolverState,
	x, y int,
	newDomain []rune,
) {
	domains[x][y] = newDomain
	state.Versions[x][y]++

	if len(newDomain) > 1 {
		heap.Push(&state.Heap, CellEntry{
			X:       x,
			Y:       y,
			Size:    len(newDomain),
			Version: state.Versions[x][y],
		})
	}
}

func Propagation(grid [][]rune, domains [][][]rune, historic *[]DomainChangments, initialQueue []Point, state *SolverState) bool {
	queue := make([]Point, 0, len(initialQueue)*2)
	queue = append(queue, initialQueue...)

	queued := make([][]bool, len(grid))
	for x := range grid {
		queued[x] = make([]bool, len(grid[x]))
	}
	for _, p := range queue {
		queued[p.X][p.Y] = true
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		x, y := current.X, current.Y
		queued[x][y] = false

		if grid[x][y] == '#' {
			continue
		}

		remaining, ok := FilterDomain(grid, domains, x, y)
		if !ok {
			return false
		}

		// No changment
		if len(remaining) == len(domains[x][y]) {
			continue
		}

		*historic = append(*historic, DomainChangments{x, y, domains[x][y]})
		SetDomain(domains, state, x, y, remaining)

		for _, dir := range directions {
			nx := x + dir.X
			ny := y + dir.Y
			if nx < 0 || nx >= len(grid) || ny < 0 || ny >= len(grid[nx]) {
				continue
			}
			if grid[nx][ny] == '#' || queued[nx][ny] {
				continue
			}
			queue = append(queue, Point{nx, ny})
			queued[nx][ny] = true
		}
	}
	return true
}

type DomainChangments struct {
	X   int
	Y   int
	Old []rune
}

func Backtracking(grid [][]rune, domains [][][]rune, historic *[]DomainChangments, initialQueue []Point, state *SolverState) bool {

	if !Propagation(grid, domains, historic, initialQueue, state) {
		return false
	}

	// Search for the case with less possibilities
	bestX, bestY := -1, -1
	found := false

	for state.Heap.Len() > 0 {
		entry := heap.Pop(&state.Heap).(CellEntry)

		x, y := entry.X, entry.Y

		// Entrée périmée : le domaine a changé depuis.
		if entry.Version != state.Versions[x][y] {
			continue
		}

		if entry.Size != len(domains[x][y]) {
			continue
		}

		// Première entrée valide = plus petit domaine.
		bestX = x
		bestY = y
		found = true
		break
	}

	// If each case has a defined form
	if !found {
		// Recreate the grid
		solvedGrid := make([][]rune, len(grid))
		for x := range grid {
			solvedGrid[x] = make([]rune, len(grid[x]))
			for y := range grid[x] {
				if grid[x][y] == '#' {
					solvedGrid[x][y] = '#'
				} else {
					if len(domains[x][y]) != 1 {
						return false
					}
					solvedGrid[x][y] = domains[x][y][0]
				}
			}
		}

		// Check if single connected
		if !IsSingleLoop(solvedGrid) {
			return false
		}

		// Definitly the correct grid
		// Copy to the original grid
		for x := range grid {
			copy(grid[x], solvedGrid[x])
		}

		return true
	}

	// Try each possible form for this case
	for _, candidate := range domains[bestX][bestY] {
		mark := len(*historic) // Index of the new domain changment

		oldDomain := domains[bestX][bestY]

		*historic = append(*historic, DomainChangments{bestX, bestY, oldDomain})

		SetDomain(domains, state, bestX, bestY, []rune{candidate})

		// New Queue for Backtracking of candidate
		candidateQueue := []Point{{bestX, bestY}}
		for _, dir := range directions {
			nx := bestX + dir.X
			ny := bestY + dir.Y
			if nx < 0 || nx >= len(grid) || ny < 0 || ny >= len(grid[nx]) {
				continue
			}
			if grid[nx][ny] != '#' {
				candidateQueue = append(candidateQueue, Point{nx, ny})
			}
		}

		// Backtracking:
		//fmt.Printf("Back with %d,%d,%s\n", bestX, bestY, string(candidate))
		if Backtracking(grid, domains, historic, candidateQueue, state) {
			return true
		}

		// Not a solution -> Remove all above the mark
		for i := len(*historic) - 1; i >= mark; i-- {
			change := (*historic)[i]
			SetDomain(domains, state, change.X, change.Y, change.Old)
		}
		*historic = (*historic)[:mark]
	}

	return false
}

func Part2(file *os.File) {

	grid := [][]rune{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		grid = append(grid, []rune(line))

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	rows := len(grid)
	if rows == 0 {
		return
	}

	// Each case has a list of possible forms
	domains := make([][][]rune, rows)
	for x := range rows {
		domains[x] = make([][]rune, len(grid[x]))
		for y, r := range grid[x] {
			switch r {
			case '.':
				// Append all candidates
				domains[x][y] = append([]rune(nil), candidates...)
			case '#':
				// No possible connexion
			default:
				// Already known trace
				domains[x][y] = []rune{r}
			}
		}
	}

	// Make the SolverState
	state := SolverState{Versions: make([][]int, len(grid))}
	for x := range grid {
		state.Versions[x] = make([]int, len(grid[x]))

		for y := range grid[x] {
			if grid[x][y] != '#' && len(domains[x][y]) > 1 {
				heap.Push(&state.Heap, CellEntry{
					X:       x,
					Y:       y,
					Size:    len(domains[x][y]),
					Version: 0,
				})
			}
		}
	}

	var historic []DomainChangments

	// InitialQueue
	var initialQueue []Point
	for x := range grid {
		for y := range grid[x] {
			if grid[x][y] != '#' {
				initialQueue = append(initialQueue, Point{x, y})
			}
		}
	}

	// Backtracking
	if !Backtracking(grid, domains, &historic, initialQueue, &state) {
		fmt.Println("No solution found")
		return
	}

	fmt.Println("Backtracking finished")

	costs := map[rune]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}

	totalCost := 0

	for x, row := range grid {
		for y, r := range row {
			if baseCost, ok := costs[r]; ok {
				positionFactor := 1 + x + 1000*y
				totalCost += baseCost * positionFactor
			}
		}
	}

	fmt.Println(totalCost)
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
