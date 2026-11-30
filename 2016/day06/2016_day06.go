package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func getKeyOfMaxValue(m map[string]int) (string, int) {
	var maxKey string
	var maxValue int
	found := false

	for key, value := range m {
		if !found || value > maxValue {
			maxKey = key
			maxValue = value
			found = true
		}
	}

	return maxKey, maxValue
}

func getKeyOfMinValue(m map[string]int) (string, int) {
	var minKey string
	var minValue int
	found := false

	for key, value := range m {
		if !found || value < minValue {
			minKey = key
			minValue = value
			found = true
		}
	}

	return minKey, minValue
}

func Part1(file *os.File) {

	reader := bufio.NewReader(file)
	firstLine, _ := reader.ReadString('\n')
	lineSize := len(strings.TrimSpace(firstLine))
	_, err := file.Seek(0, 0)
	if err != nil {
		panic(err)
	}

	columns := make([]map[string]int, lineSize)
	for i := range columns {
		columns[i] = make(map[string]int)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		for index, character := range line {
			columns[index][string(character)]++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	result := ""

	for _, dict := range columns {
		maxKey, _ := getKeyOfMaxValue(dict)
		result += maxKey
	}

	fmt.Println(result)

}

func Part2(file *os.File) {

	reader := bufio.NewReader(file)
	firstLine, _ := reader.ReadString('\n')
	lineSize := len(strings.TrimSpace(firstLine))
	_, err := file.Seek(0, 0)
	if err != nil {
		panic(err)
	}

	columns := make([]map[string]int, lineSize)
	for i := range columns {
		columns[i] = make(map[string]int)
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		for index, character := range line {
			columns[index][string(character)]++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	result := ""

	for _, dict := range columns {
		maxKey, _ := getKeyOfMinValue(dict)
		result += maxKey
	}

	fmt.Println(result)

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
