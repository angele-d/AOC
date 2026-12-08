package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReverseString(input string) string {
	runes := []rune(input)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}

func Part1(data []byte) {

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	start, _ := strconv.Atoi(strings.TrimPrefix(lines[1], "Password start: "))
	length, _ := strconv.Atoi(strings.TrimPrefix(lines[2], "Password length: "))

	totalLength := len(seed)
	step := 0
	for totalLength < start+length {
		toCopy := seed[(step):(step*2 + 1)]
		reverseCopy := ReverseString(toCopy)
		seed += reverseCopy
		step += 1
		totalLength += step
	}

	fmt.Println(seed[start-1 : start+length-1])
}

func triangular(k int64) int64 {
	// Total Len added to the seed after k step = 1+2+...+k
	return k * (k + 1) / 2
}

func GetLetterAt(seed []byte, position int64) byte {
	initialLength := int64(len(seed))

	// While the position isn't in the initial seed
	for position >= initialLength {
		// offset = xth character added after the initial seed
		offset := position - initialLength

		// Double high until we reach the offset
		low, high := int64(0), int64(1)
		for triangular(high) <= offset {
			high *= 2
		}

		// Dichotomic research on the offset :
		for low+1 < high {
			mid := low + (high-low)/2
			if triangular(mid) <= offset {
				low = mid
			} else {
				high = mid
			}
		}
		// We just found at which step the character has been added
		k := low

		// Position where starts the extension of step k
		stageStart := initialLength + triangular(k)
		// Position of the character inside this extension
		delta := position - stageStart

		// Reverse the string to find the correct character
		position = 2*k - delta
	}

	// Character in the initial seed
	return seed[int(position)]
}

func Part2(data []byte) {

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	seed := strings.TrimPrefix(lines[0], "Seed: ")
	start, _ := strconv.ParseInt(strings.TrimPrefix(lines[1], "Password start: "), 10, 64)
	length, _ := strconv.ParseInt(strings.TrimPrefix(lines[2], "Password length: "), 10, 64)

	start = start + 100000000000000

	result := make([]byte, int(length))

	for i := range length {
		result[int(i)] = GetLetterAt([]byte(seed), start-1+i)
	}

	fmt.Println(string(result))
}

func main() {
	data, _ := os.ReadFile(os.Args[1])

	Part1(data)
	Part2(data)

}
