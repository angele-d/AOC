package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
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
	var maxKey string
	var maxValue int
	found := false

	for key, value := range m {
		if !found || value < maxValue {
			maxKey = key
			maxValue = value
			found = true
		}
	}

	return maxKey, maxValue
}

func Part1(file *os.File) {
	ids := make(map[string]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		ids[line]++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	firstMaxIds, _ := getKeyOfMaxValue(ids)
	delete(ids, firstMaxIds)
	secondMaxIds, _ := getKeyOfMaxValue(ids)
	delete(ids, secondMaxIds)
	thirdMaxIds, _ := getKeyOfMaxValue(ids)
	delete(ids, thirdMaxIds)

	firstInt, _ := strconv.Atoi(firstMaxIds)
	secondInt, _ := strconv.Atoi(secondMaxIds)
	thirdInt, _ := strconv.Atoi(thirdMaxIds)

	fmt.Println(firstInt * secondInt * thirdInt)

}

func Part2(file *os.File) {
	ids := make(map[string]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		ids[line]++
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	firstMaxIds, _ := getKeyOfMinValue(ids)
	delete(ids, firstMaxIds)
	secondMaxIds, _ := getKeyOfMinValue(ids)
	delete(ids, secondMaxIds)
	thirdMaxIds, _ := getKeyOfMinValue(ids)
	delete(ids, thirdMaxIds)

	firstInt, _ := strconv.Atoi(firstMaxIds)
	secondInt, _ := strconv.Atoi(secondMaxIds)
	thirdInt, _ := strconv.Atoi(thirdMaxIds)

	fmt.Println(firstInt * secondInt * thirdInt)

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
