package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func isValid(line string, lenInstruction int) bool {
	occurences := make([]string, lenInstruction)
	for i, letter := range line {
		instrIndex := i % lenInstruction
		if string(letter) != "?" {
			if occurences[instrIndex] == "" {
				occurences[instrIndex] = string(letter)
			} else if occurences[instrIndex] != string(letter) {
				return false
			}
		}
	}
	return true
}

func Part1(file *os.File) {
	nb_instructions := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		for lenInstruction := 1; lenInstruction <= len(line); lenInstruction++ {
			if isValid(line, lenInstruction) {
				nb_instructions += lenInstruction
				break
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(nb_instructions)

}

func Part2(file *os.File) {
	fullline := ""

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)
		fullline += line
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	for lenInstruction := 1; lenInstruction <= len(fullline); lenInstruction++ {
		if isValid(fullline, lenInstruction) {
			fmt.Println(lenInstruction)
			break
		}
	}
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
