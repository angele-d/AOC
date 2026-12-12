package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"os"
	"regexp"
	"strings"
)

func PrintGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}

const (
	Up    = 0
	Down  = 1
	Left  = 2
	Right = 3
)
const INF int64 = 1 << 60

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

type EntryPoints struct {
	Top Point
}

type Room struct {
	Recursive [][]rune
	Distances [9][4][4]int64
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

func BFS(grid [][]rune, length int) [4][4]int64 {
	// Up Down Left Right
	entryPoints := [4]Point{{0, length / 2}, {length - 1, length / 2}, {length / 2, 0}, {length / 2, length - 1}}

	roomDistances := [4][4]int64{}
	for i := range entryPoints {
		for j := range entryPoints {
			roomDistances[i][j] = INF
		}
		roomDistances[i][i] = 0
	}

	for i := range entryPoints {

		distances := make(map[Point]int64)

		queue := []Point{entryPoints[i]}
		distances[entryPoints[i]] = 0

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

			for _, dir := range directions {
				next := Point{
					X: current.X + dir.X,
					Y: current.Y + dir.Y,
				}

				if elt, exists := GetRune(grid, next.X, next.Y); exists {
					if elt == '.' {
						if _, visited := distances[next]; !visited {
							distances[next] = distances[current] + 1
							queue = append(queue, next)
						}
					}
				}
			}
		}

		for j := i + 1; j < 4; j++ {
			if distance, exists := distances[entryPoints[j]]; exists {
				roomDistances[i][j] = distance
				roomDistances[j][i] = distance
			}
		}
	}

	return roomDistances
}

func NodeID(row, col, width int, direction int) int {
	roomIndex := row*width + col
	return roomIndex*4 + direction
}

type Edge struct {
	To     int
	Weigth int64
}
type Graph [][]Edge

func AddEdge(graph Graph, from, to int, weight int64) {
	graph[from] = append(graph[from], Edge{to, weight})
	graph[to] = append(graph[to], Edge{from, weight})
}

//

type Item struct {
	Node     int
	Distance int64
}
type PriorityQueue []Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Item))
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func Dijkstra(graph Graph, start int) []int64 {
	distances := make([]int64, len(graph))
	for i := range distances {
		distances[i] = INF
	}
	distances[start] = 0

	pq := &PriorityQueue{{start, 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		current := heap.Pop(pq).(Item)
		if current.Distance > distances[current.Node] {
			continue
		}
		for _, neighbor := range graph[current.Node] {
			newDistance := current.Distance + neighbor.Weigth
			if newDistance < distances[neighbor.To] {
				distances[neighbor.To] = newDistance
				heap.Push(pq, Item{neighbor.To, newDistance})
			}
		}
	}
	return distances
}

//

func CalculateRecursiveDistance(recursive [][]rune, rooms map[rune]Room, previousLevel int) [4][4]int64 {
	width := len(recursive)

	graph := make(Graph, width*width*4)

	// Intern connexions
	for row := range width {
		for col := range width {
			subRoomID := recursive[row][col]
			distances := rooms[subRoomID].Distances[previousLevel]

			for from := range 4 {
				for to := from + 1; to < 4; to++ {
					dist := distances[from][to]
					if dist == INF {
						continue
					}
					AddEdge(graph, NodeID(row, col, width, from), NodeID(row, col, width, to), dist)
				}
			}
		}
	}

	// Connexions between rooms
	for row := range width {
		for col := range width {
			// Right
			if col+1 < width {
				AddEdge(graph, NodeID(row, col, width, Right), NodeID(row, col+1, width, Left), 1)
			}
			// Down
			if row+1 < width {
				AddEdge(graph, NodeID(row, col, width, Down), NodeID(row+1, col, width, Up), 1)
			}
		}
	}

	// 4 entryNodes
	mid := width / 2
	entryNodes := [4]int{NodeID(0, mid, width, Up), NodeID(width-1, mid, width, Down), NodeID(mid, 0, width, Left), NodeID(mid, width-1, width, Right)}

	// Dijkstra
	var result [4][4]int64

	for from := range 4 {
		distances := Dijkstra(graph, entryNodes[from])

		for to := range 4 {
			result[from][to] = distances[entryNodes[to]]
		}
	}

	return result
}

func Part1(file *os.File) {

	rooms := make(map[rune]Room)

	currentRoom := '/'
	recursive := [][]rune{}
	mundane := [][]rune{}

	re := regexp.MustCompile(`\"\w\"`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		if strings.Contains(line, "Room") {
			if currentRoom != '/' {
				lenGrid := len(recursive)
				dists := BFS(mundane, lenGrid)
				distances := [9][4][4]int64{}
				distances[0] = dists
				rooms[currentRoom] = Room{Recursive: recursive, Distances: distances}
				recursive = [][]rune{}
				mundane = [][]rune{}
			}
			strCurrent := re.FindString(line)
			currentRoom = rune(strCurrent[1])
		} else if line != "" {
			if line[0] == '.' || line[0] == '#' {
				mundane = append(mundane, []rune(line))
			} else {
				recursive = append(recursive, []rune(line))
			}
		}
	}
	lenGrid := len(recursive)
	dists := BFS(mundane, lenGrid)
	distances := [9][4][4]int64{}
	distances[0] = dists
	rooms[currentRoom] = Room{Recursive: recursive, Distances: distances}
	recursive = [][]rune{}
	mundane = [][]rune{}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	for element, value := range rooms {
		fmt.Printf("Room %c: ", element)
		fmt.Println(value)
	}

	// Recursive part
	for level := 1; level <= 8; level++ {
		for idRoom := range rooms {
			room := rooms[idRoom]

			room.Distances[level] = CalculateRecursiveDistance(room.Recursive, rooms, level-1)
			rooms[idRoom] = room
		}
	}

	fmt.Println(rooms['T'].Distances[8][Left][Right])
}

func Part2(file *os.File) {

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
