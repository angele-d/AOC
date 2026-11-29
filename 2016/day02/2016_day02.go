package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	X int
	Y int
}

func Part1() {
	file, err := os.Open("2016_day02_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	buttons := make(map[Point]string)
	buttons[Point{X: 0, Y: 0}] = "1"
	buttons[Point{X: 0, Y: 1}] = "2"
	buttons[Point{X: 0, Y: 2}] = "3"
	buttons[Point{X: 1, Y: 0}] = "4"
	buttons[Point{X: 1, Y: 1}] = "5"
	buttons[Point{X: 1, Y: 2}] = "6"
	buttons[Point{X: 2, Y: 0}] = "7"
	buttons[Point{X: 2, Y: 1}] = "8"
	buttons[Point{X: 2, Y: 2}] = "9"

	finalOutput := ""
	lastPoint := Point{X: 1, Y: 1}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		for _, instruction := range line {
			switch instruction {
			case 'U':
				if lastPoint.X == 0 {
					continue
				}
				lastPoint.X--
			case 'D':
				if lastPoint.X == 2 {
					continue
				}
				lastPoint.X++
			case 'L':
				if lastPoint.Y == 0 {
					continue
				}
				lastPoint.Y--
			case 'R':
				if lastPoint.Y == 2 {
					continue
				}
				lastPoint.Y++
			default:
				panic("Invalid instruction")
			}

		}
		finalOutput += buttons[lastPoint]
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(finalOutput)
}

func Part2() {
	file, err := os.Open("2016_day02_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	buttons := make(map[Point]string)
	buttons[Point{X: 0, Y: 2}] = "1"
	buttons[Point{X: 1, Y: 1}] = "2"
	buttons[Point{X: 1, Y: 2}] = "3"
	buttons[Point{X: 1, Y: 3}] = "4"
	buttons[Point{X: 2, Y: 0}] = "5"
	buttons[Point{X: 2, Y: 1}] = "6"
	buttons[Point{X: 2, Y: 2}] = "7"
	buttons[Point{X: 2, Y: 3}] = "8"
	buttons[Point{X: 2, Y: 4}] = "9"
	buttons[Point{X: 3, Y: 1}] = "A"
	buttons[Point{X: 3, Y: 2}] = "B"
	buttons[Point{X: 3, Y: 3}] = "C"
	buttons[Point{X: 4, Y: 2}] = "D"

	finalOutput := ""
	lastPoint := Point{X: 2, Y: 0}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		for _, instruction := range line {
			X_temp := lastPoint.X
			Y_temp := lastPoint.Y
			switch instruction {
			case 'U':
				X_temp--
			case 'D':
				X_temp++
			case 'L':
				Y_temp--
			case 'R':
				Y_temp++
			default:
				panic("Invalid instruction")
			}
			if 0 <= X_temp && X_temp <= 4 {
				if X_temp == 0 || X_temp == 4 {
					if Y_temp == 2 {
						lastPoint.X = X_temp
						lastPoint.Y = Y_temp
					}
				} else if X_temp == 1 || X_temp == 3 {
					if 1 <= Y_temp && Y_temp <= 3 {
						lastPoint.X = X_temp
						lastPoint.Y = Y_temp
					}
				} else if X_temp == 2 {
					if 0 <= Y_temp && Y_temp <= 4 {
						lastPoint.X = X_temp
						lastPoint.Y = Y_temp
					}
				}
			}
		}
		finalOutput += buttons[lastPoint]
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(finalOutput)
}

func main() {

	Part1()
	fmt.Println("---")
	Part2()

}
