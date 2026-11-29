package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func Part1(values []string) {
	result := Point{X: 0, Y: 0}
	dir := 0 // 0: North, 1: East, 2: South, 3: West

	for _, value := range values {
		direction := value[0]
		distance, err := strconv.Atoi(value[1:])
		if err != nil {
			panic(err)
		}
		switch direction {
		case 'R':
			dir = (dir + 1) % 4
		case 'L':
			dir = (dir + 3) % 4
		default:
			panic("Invalid direction")
		}

		switch dir {
		case 0: // North
			result.Y += distance
		case 1: // East
			result.X += distance
		case 2: // South
			result.Y -= distance
		case 3: // West
			result.X -= distance
		}
	}

	fmt.Println(abs(result.X) + abs(result.Y))
}

func Part2(values []string) {
	result := Point{X: 0, Y: 0}
	dir := 0 // 0: North, 1: East, 2: South, 3: West
	visited := make(map[Point]bool)
	visited[result] = true

	for _, value := range values {
		direction := value[0]
		distance, err := strconv.Atoi(value[1:])
		if err != nil {
			panic(err)
		}
		switch direction {
		case 'R':
			dir = (dir + 1) % 4
		case 'L':
			dir = (dir + 3) % 4
		default:
			panic("Invalid direction")
		}

		switch dir {
		case 0: // North
			for i := 1; i <= distance; i++ {
				result.Y += 1
				if visited[result] {
					fmt.Println(abs(result.X) + abs(result.Y))
					return
				}
				visited[result] = true
			}
		case 1: // East
			for i := 1; i <= distance; i++ {
				result.X += 1
				if visited[result] {
					fmt.Println(abs(result.X) + abs(result.Y))
					return
				}
				visited[result] = true
			}
		case 2: // South
			for i := 1; i <= distance; i++ {
				result.Y -= 1
				if visited[result] {
					fmt.Println(abs(result.X) + abs(result.Y))
					return
				}
				visited[result] = true
			}
		case 3: // West
			for i := 1; i <= distance; i++ {
				result.X -= 1
				if visited[result] {
					fmt.Println(abs(result.X) + abs(result.Y))
					return
				}
				visited[result] = true
			}
		}
	}
}

func main() {
	data, err := os.ReadFile("datas/2016_day01_data")
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	values := strings.Split(input, ", ")

	Part1(values)
	fmt.Println("---")
	Part2(values)

}
