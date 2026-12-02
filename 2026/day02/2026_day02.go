package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func Part1(data []byte) {

	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	currentpos := 0
	dist := 0

	dataStr := strings.TrimSpace(string(data))
	for _, letter := range dataStr {
		letterindex := slices.Index(waypoints, string(letter))

		if letterindex-currentpos == 0 {
			dist += 6

		} else {
			if letterindex-currentpos < 0 {
				dist += 6 + letterindex - currentpos
			} else {
				dist += abs(letterindex - currentpos)
			}

		}

		currentpos = letterindex
	}

	fmt.Println(dist)
}

func Part2(data []byte) {

	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	currentpos := 0
	dist := 0

	dataStr := strings.TrimSpace(string(data))
	occurences := [6]int{}
	for _, letter := range dataStr {
		index := slices.Index(waypoints, string(letter))
		occurences[index]++
	}

	for remaining := len(dataStr); remaining > 0; remaining-- {
		for x := range 6 {
			newIndex := (currentpos - x + 6) % 6
			if occurences[newIndex] > 0 {
				dist += 6 - x
				occurences[newIndex]--
				currentpos = newIndex
				break
			}
		}
	}
	fmt.Println(dist)
}

func main() {
	data, _ := os.ReadFile(os.Args[1])

	Part1(data)
	Part2(data)

}
