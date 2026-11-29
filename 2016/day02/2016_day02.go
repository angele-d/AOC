package main

import (
	"fmt"
	"os"
	"strings"
)

func Part1(values []string) {

}

func Part2(values []string) {

}

func main() {
	data, err := os.ReadFile("2016_day02_data")
	if err != nil {
		panic(err)
	}
	input := strings.TrimSpace(string(data))

	values := strings.Split(input, ", ")

	Part1(values)
	fmt.Println("---")
	Part2(values)

}
