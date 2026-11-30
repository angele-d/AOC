package main

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func Part1(data []byte) {
	dataStr := string(data)
	index := 0
	password := ""

	for len(password) < 8 {
		toHash := dataStr + strconv.Itoa(index)
		hash := md5.Sum([]byte(toHash))
		hashStr := hex.EncodeToString(hash[:])
		if strings.HasPrefix(hashStr, "00000") {
			password += string(hashStr[5])
		}

		index++
	}

	fmt.Println(password)
}

func Part2(data []byte) {
	dataStr := string(data)
	index := 0
	password := make([]string, 8)
	for index := range password {
		password[index] = "_"
	}

	foundHash := 0

	for foundHash < 8 {
		toHash := dataStr + strconv.Itoa(index)
		hash := md5.Sum([]byte(toHash))
		hashStr := hex.EncodeToString(hash[:])
		if strings.HasPrefix(hashStr, "00000") {
			if strings.Contains("0123456789", string(hashStr[5])) {
				position, _ := strconv.Atoi(string(hashStr[5]))
				character := string(hashStr[6])
				if position <= 7 && password[position] == "_" {
					password[position] = character
					foundHash++
				}
			}
		}

		index++
	}

	passwordStr := ""
	for _, elt := range password {
		passwordStr += elt
	}
	fmt.Println(passwordStr)
}

func main() {
	data, _ := os.ReadFile(os.Args[1])

	Part1(data)
	Part2(data)

}
