package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func getCorners(m map[int][]int) []int {
	var maxKey []int
	for key, value := range m {
		if len(value) == 2 {
			maxKey = append(maxKey, key)
		}
	}
	return maxKey
}

func BFS(m map[int][]int, starts []int) map[int][]int {
	distances := make(map[int][]int)

	for _, start := range starts {

		visited := make(map[int]bool)
		queue := []int{start}
		queueDist := []int{0}
		visited[start] = true

		for len(queue) > 0 {
			current := queue[0]
			dist := queueDist[0]
			queue = queue[1:]
			queueDist = queueDist[1:]

			distances[current] = append(distances[current], dist)

			for _, neighbor := range m[current] {
				if !visited[neighbor] {
					visited[neighbor] = true
					queue = append(queue, neighbor)
					queueDist = append(queueDist, dist+1)
				}
			}
		}
	}

	return distances
}

func Part1(file *os.File) int {

	myMap := make(map[int][]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		dashSplit := strings.Split(line, "-")
		leftNumber, _ := strconv.Atoi(dashSplit[0])
		commaSplit := strings.Split(dashSplit[1], ",")
		for _, comma := range commaSplit {
			commaInt, _ := strconv.Atoi(string(comma))
			valuesLeft := myMap[leftNumber]
			if !slices.Contains(valuesLeft, commaInt) {
				myMap[leftNumber] = append(myMap[leftNumber], commaInt)
				myMap[commaInt] = append(myMap[commaInt], leftNumber)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	corners := getCorners(myMap)
	distances := BFS(myMap, corners)

	for point, dist := range distances {
		if dist[0] == dist[1] && dist[1] == dist[2] && dist[3] == dist[0] {
			fmt.Println(point)
			return dist[0]
		}
	}
	return -1
}

type Point struct {
	X int
	Y int
}

func ConstrGrid(m map[int][]int, corners []int, lengthSquare int) map[int]Point {
	distances := BFS(m, corners)

	fmt.Println(lengthSquare)
	fmt.Println(distances[corners[0]])
	fmt.Println(distances[corners[1]])
	fmt.Println(distances[corners[2]])
	fmt.Println(distances[corners[3]])

	A := 0
	B := -1
	C := -1
	for i := 1; i < 4; i++ {
		if distances[corners[0]][i] == lengthSquare {
			if B == -1 {
				B = i
			} else {
				C = i
			}
		}
	}
	println(A, B, C)
	fmt.Println(corners[A], corners[B], corners[C])

	grid := make(map[int]Point)
	for id, dists := range distances {
		fmt.Println(id, dists)
		x := (dists[A] - dists[B] + lengthSquare) / 2
		y := (dists[A] - dists[C] + lengthSquare) / 2
		grid[id] = Point{X: x, Y: y}
	}

	return grid
}

type Transform func(x, y int) (int, int)

func FindTransform(p1, p2, p3 Point, q1, q2, q3 Point) Transform {
	transforms := []Transform{
		func(x, y int) (int, int) { return x, y },   //id
		func(x, y int) (int, int) { return -y, x },  //rotate 90°
		func(x, y int) (int, int) { return -x, -y }, //rotate 180°
		func(x, y int) (int, int) { return y, -x },  //rotate 270°
		func(x, y int) (int, int) { return -x, y },  //symmetry X
		func(x, y int) (int, int) { return x, -y },  //symmetry Y
		func(x, y int) (int, int) { return y, x },   //symmetry diag
		func(x, y int) (int, int) { return -y, -x }, //symmetry other diag
	}

	dx2, dy2 := p2.X-p1.X, p2.Y-p1.Y // Diff btw 2 & 1 of the basic ones
	dx3, dy3 := p3.X-p1.X, p3.Y-p1.Y // Diff btw 3 & 1 of the basic ones

	wx2, wy2 := q2.X-q1.X, q2.Y-q1.Y // Diff btw 2 & 1 of the researched one
	wx3, wy3 := q3.X-q1.X, q3.Y-q1.Y // Diff btw 3 & 1 of the researched one

	for _, transform := range transforms {
		// next transformation
		tx2, ty2 := transform(dx2, dy2)
		tx3, ty3 := transform(dx3, dy3)

		// Do t and w match ?
		if tx2 == wx2 && ty2 == wy2 && tx3 == wx3 && ty3 == wy3 {
			return transform
		}
	}

	panic("No valid transformation found")
}

func Part2(file *os.File, lengthSquare int) {

	myMap := make(map[int][]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		dashSplit := strings.Split(line, "-")
		leftNumber, _ := strconv.Atoi(dashSplit[0])
		commaSplit := strings.Split(dashSplit[1], ",")
		for _, comma := range commaSplit {
			commaInt, _ := strconv.Atoi(string(comma))
			valuesLeft := myMap[leftNumber]
			if !slices.Contains(valuesLeft, commaInt) {
				myMap[leftNumber] = append(myMap[leftNumber], commaInt)
				myMap[commaInt] = append(myMap[commaInt], leftNumber)
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	corners := getCorners(myMap)
	grid := ConstrGrid(myMap, corners, lengthSquare)
	fmt.Println(grid)

	//coordId123 := []Point{{11, 20}, {10, 22}, {12, 20}}
	coordId123 := []Point{{47, 30}, {29, 59}, {56, 35}}
	//p2026 := grid[7]
	p2026 := grid[2026]

	transform := FindTransform(grid[1], grid[2], grid[3], coordId123[0], coordId123[1], coordId123[2])

	rx, ry := transform(p2026.X-grid[1].X, p2026.Y-grid[1].Y)
	resultX := rx + coordId123[0].X
	resultY := ry + coordId123[0].Y
	fmt.Println(resultX, resultY)

}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer file.Close()

	length := Part1(file)

	filepart2, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	defer filepart2.Close()

	Part2(filepart2, length)

}
