package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func isPalindrome(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}

func IsAvailable(available []string, unavailable []string) bool {
	for _, sentence := range unavailable {
		for i := 0; i < len(sentence)-3; i++ {
			substring := sentence[i : i+4]
			if isPalindrome(substring) && substring[0] != substring[1] {
				return false
			}
		}
	}

	for _, sentence := range available {
		for i := 0; i < len(sentence)-3; i++ {
			substring := sentence[i : i+4]
			if isPalindrome(substring) && substring[0] != substring[1] {
				return true
			}
		}
	}

	return false
}

func Part1(file *os.File) {

	iPsNumber := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		available := make([]string, 0)
		unavailable := make([]string, 0)

		line := scanner.Text()
		line = strings.TrimSpace(line)

		for strings.Contains(line, "[") == true {
			indexBL := strings.Index(line, "[")
			available = append(available, line[:indexBL])
			indexBR := strings.Index(line, "]")
			unavailable = append(unavailable, line[indexBL+1:indexBR])
			line = line[indexBR+1:]
		}
		available = append(available, line)

		if IsAvailable(available, unavailable) {
			iPsNumber++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(iPsNumber)

}

func IsAvailablePart2(available []string, unavailable []string) bool {
	reversedToFind := make([]string, 0)

	for _, sentence := range unavailable {
		for i := 0; i < len(sentence)-2; i++ {
			substring := sentence[i : i+3]
			if isPalindrome(substring) && substring[0] != substring[1] {
				reversed := ""
				reversed += string(substring[1])
				reversed += string(substring[0])
				reversed += string(substring[1])
				reversedToFind = append(reversedToFind, reversed)
			}
		}
	}

	for _, sentence := range available {
		for i := 0; i < len(sentence)-2; i++ {
			substring := sentence[i : i+3]
			if isPalindrome(substring) && substring[0] != substring[1] {
				if slices.Contains(reversedToFind, substring) {
					return true
				}
			}
		}
	}

	return false
}

func Part2(file *os.File) {

	iPsNumber := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		available := make([]string, 0)
		unavailable := make([]string, 0)

		line := scanner.Text()
		line = strings.TrimSpace(line)

		for strings.Contains(line, "[") == true {
			indexBL := strings.Index(line, "[")
			available = append(available, line[:indexBL])
			indexBR := strings.Index(line, "]")
			unavailable = append(unavailable, line[indexBL+1:indexBR])
			line = line[indexBR+1:]
		}
		available = append(available, line)

		if IsAvailablePart2(available, unavailable) {
			iPsNumber++
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(iPsNumber)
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
