package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func SearchInLine(line string) int {
	letters := make(map[string]int)

	bracketsep := strings.Split(line, "[")
	checksum := strings.Split(bracketsep[1], "]")[0]
	dashsep := strings.Split(bracketsep[0], "-")
	names := dashsep[:len(dashsep)-1]
	sectorId, _ := strconv.Atoi(string(dashsep[len(dashsep)-1]))

	for _, name := range names {
		for _, letter := range name {
			letterStr := string(letter)
			letters[letterStr]++
		}
	}

	sameLen := make(map[int][]string)
	for key, value := range letters {
		sameLen[value] = append(sameLen[value], key)
	}

	keys := make([]int, 0, len(sameLen))
	for key := range sameLen {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i] > keys[j]
	})

	allFound := 0
	for _, key := range keys {
		if len(sameLen[key]) > 5-allFound {
			sort.Slice(sameLen[key], func(i, j int) bool {
				return sameLen[key][i] < sameLen[key][j]
			})
			for _, letter := range sameLen[key] {
				if allFound < 5 && strings.Contains(checksum, letter) {
					allFound++
				} else if allFound < 5 && !strings.Contains(checksum, letter) {
					return 0
				}
			}
		} else {
			for _, letter := range sameLen[key] {
				if allFound < 5 && strings.Contains(checksum, letter) {
					allFound++
				} else if allFound < 5 && !strings.Contains(checksum, letter) {
					return 0
				}
			}
		}
	}
	return sectorId
}

func Part1() {
	file, err := os.Open("2016_day04_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	result := 0

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		result += SearchInLine(line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	fmt.Println(result)
}

func Part2() {
	file, err := os.Open("2016_day04_data")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		bracketsep := strings.Split(line, "[")
		dashsep := strings.Split(bracketsep[0], "-")
		names := dashsep[:len(dashsep)-1]
		sectorId, _ := strconv.Atoi(string(dashsep[len(dashsep)-1]))

		sentence := ""

		for _, name := range names {
			for _, letter := range name {
				indexLetter := (int(letter)-'a'+sectorId)%26 + 'a'
				letterStr := string(rune(indexLetter))
				sentence += letterStr
			}
			sentence += " "
		}
		if sentence == "northpole object storage " {
			fmt.Println(sectorId)
			return
		}

	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

}

func main() {
	Part1()
	fmt.Println("-----")
	Part2()
}
