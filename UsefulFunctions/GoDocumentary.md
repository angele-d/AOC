
<h1>Go Documentation</h1>

- [FILE LECTURE](#file-lecture)
  - [1-line file - ReadFile](#1-line-file---readfile)
  - [Multiple-line file - bufio.Scanner : Read file line by line](#multiple-line-file---bufioscanner--read-file-line-by-line)
  - [Read the first line then go back to the beginning of the file](#read-the-first-line-then-go-back-to-the-beginning-of-the-file)
- [CONVERTIONS](#convertions)
  - [String - int](#string---int)
  - [ASCII (int) - Letter](#ascii-int---letter)
  - [Bool - String](#bool---string)
  - [Float - String](#float---string)
- [TYPES](#types)
  - [Slices = Dynamic arrays](#slices--dynamic-arrays)
    - [Build a slice of map of string to int](#build-a-slice-of-map-of-string-to-int)
  - [Grid = \[\]string or \[\]\[\]rune](#grid--string-or-rune)
  - [Maps = Hash tables](#maps--hash-tables)
    - [Get the key of the maximum value in a map](#get-the-key-of-the-maximum-value-in-a-map)
    - [To check visited elements](#to-check-visited-elements)
  - [Strings](#strings)
  - [Struct](#struct)
    - [Point](#point)
      - [Directions](#directions)
- [MODULES](#modules)
  - [math](#math)
  - [sort](#sort)
- [BASIC THINGS](#basic-things)
  - [Variables](#variables)
  - [If else](#if-else)
  - [For loop](#for-loop)
  - [While](#while)
  - [Functions](#functions)
  - [Print](#print)
- [SPECIFICS](#specifics)
  - [Manhattan distance](#manhattan-distance)
  - [is Palindrome](#is-palindrome)
  - [MD5 hash](#md5-hash)

# FILE LECTURE

## 1-line file - ReadFile

```go
package main

import (
	"fmt"
	"os"
)

func Part1(data []byte) {
	dataStr := string(data)

	fmt.Println(dataStr)
}

func Part2(data []byte) {
	dataStr := string(data)

	fmt.Println(dataStr)
}

func main() {
	data, _ := os.ReadFile(os.Args[1])

	Part1(data)
	Part2(data)

}
```

## Multiple-line file - bufio.Scanner : Read file line by line

```go
package main

import (
	"bufio"
	"fmt"
	"os"
)

func Part1(file *os.File) {

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

}

func Part2(file *os.File) {
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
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
```

## Read the first line then go back to the beginning of the file

```go
reader := bufio.NewReader(file)
firstLine, _ := reader.ReadString('\n')
lineSize := len(strings.TrimSpace(firstLine))
_, err := file.Seek(0, 0)
if err != nil {
    panic(err)
}
```


# CONVERTIONS

## String - int 

```go
import "strconv"
strconv.Atoi("123")       // string -> int
strconv.Itoa(123)         // int -> string
strconv.ParseInt("123", 10, 64) // string -> int64
strconv.ParseFloat("3.14", 64)  // string -> float64
```

## ASCII (int) - Letter

- Lowercase letters : 'a' = 97, 'b' = 98, ..., 'z' = 122
- Uppercase letters : 'A' = 65, 'B' = 66, ..., 'Z' = 90


```go
// type of letter = rune ; type of letterStr = string
for _, letter := range name {
    indexLetter := int(letter) // rune -> int
    letterStr := string(rune(indexLetter)) // int -> rune -> string
}

// type of letter = string
letter := "a"
ascii := int(letter[0]) // string -> int
```

**Exemple: Moving a lowercase letter by x positions**
```go
letter := "a"
x := 3 // Nb of positions to move the letter

ascii := int(letter[0]) // string -> int
ascii = (ascii-'a'+x)%26 + 'a' // Move the letter by x positions
newLetter := string(rune(ascii)) // int -> rune -> string

```

## Bool - String

```go
value := true
text := strconv.FormatBool(value) // bool -> string
value, err := strconv.ParseBool(text) // string -> bool
```

## Float - String

```go
value := 3.14
text := strconv.FormatFloat(value, 64) // float64 -> string
value, err := strconv.ParseFloat(text, 64) // string -> float64
```

---
# TYPES

## Slices = Dynamic arrays

```go
numbers := make([]int, 0) // Empty slice of int
numbers := make([]int, 0, 1000) // Empty slice of int with a capacity of 1000
numbers := []int{10, 20, 30, 40}
numbers = append(numbers, 50)
fmt.Println(numbers) // [10 20 30 40 50]
fmt.Println(len(numbers)) // 5
fmt.Println(numbers[0]) // First element
fmt.Println(numbers[len(numbers)-1]) // Last element
fmt.Println(numbers[1:3]) // Slice from index 1 to 3 (not included)
```

| Function | Usage |
|----------|-------|
| slices.Contains(slice, value) | Check if a slice contains a value |
| slices.Sort(slice) | Sort a slice |
| slices.Reverse(slice) | Reverse a slice |
| append(slice1, slice2...) | Append a slice to another slice |
| slices.Index(slice, value) | Get the index of a value in a slice |

### Build a slice of map of string to int

```go
length := 8
mySlice := make([]map[string]int, length)
for i := range mySlice {
    mySlice[i] = make(map[string]int)
}
```

## Grid = []string or [][]rune

```go
grid := []string{
    "....",
    ".#..",
    "..#.",
    "....",
}

// Loop through a grid
for y, line := range grid {
    for x, char := range line {
        fmt.Printf("x=%d y=%d char=%c\n", x, y, char)
    }
}
```

```go
grid := [][]rune{
    []rune("...."),
    []rune(".#.."),
    []rune("..#."),
    []rune("...."),
}

grid[1][1] = 'X'
```

## Maps = Hash tables

```go
myMap := make(map[string]int)
myMap["one"] = 1
myMap["two"] = 2
myMap["three"]++
myMap["two"]++
fmt.Println(myMap["one"]) // 1
fmt.Println(myMap["two"]) // 3
```

| Function | Usage |
|----------|-------|
| len(myMap) | Get the number of elements in a map |
| delete(myMap, key) | Delete an element from a map |
| for key, value := range myMap | Loop through a map |
| for key := range myMap | Loop through a map (only keys) |
| maps.Clone(myMap) | Clone a map |
| maps.Copy(dst, src) | Copy a map to another map |
| maps.DeleteFunc(myMap, func(key string, value int) bool { return value < 0 }) | Delete elements from a map based on a condition |
| maps.Keys(myMap) | Get the keys of a map |
| maps.Values(myMap) | Get the values of a map |
| maps.Equal(myMap1, myMap2) | Check if two maps are equal |

### Get the key of the maximum value in a map

```go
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
```

### To check visited elements

```go
visited := make(map[Point]bool)

visited[Point{X: 2, Y: 3}] = true

if visited[Point{X: 2, Y: 3}] {
    fmt.Println("Already visited !")
}
```

## Strings

```go
import "strings"
```
| Fonction | Usage |
|----------|-------|
| strings.Split(s,sep) | Spliting a string |
| strings.Fields(s) | Spliting a string by spaces |
| strings.TrimSpace(s) | Remove spaces at the beginning and at the end of a string |
| strings.Trim(s, cutset) | Remove all characters in cutset at the beginning and at the end of a string |
| strings.Contains(s, substr) | Check if a string contains a substring |
| strings.HasPrefix(s, prefix) | Check if a string starts with a prefix |
| strings.HasSuffix(s, suffix) | Check if a string ends with a suffix |
| strings.ReplaceAll(s, old, new) | Replace all occurrences of old with new in a string |
| strings.ToLower(s) | Convert a string to lowercase |
| strings.ToUpper(s) | Convert a string to uppercase |
| strings.Join(slice, sep) | Join a slice of strings with a separator |

```go
text := "12,34,56"

numbers := strings.Split(text, ",")

fmt.Println(numbers) // [12 34 56]
```

## Struct

### Point

```go
type Point struct {
    X int
    Y int
}

func main() {
    p := Point{X: 1, Y: 2}
    fmt.Println(p) // {1 2}
    fmt.Println(p.X) // 1
}
```

#### Directions

```go
directions := []Point{
    {X: 0, Y: -1}, // Up
    {X: 0, Y: 1},  // Down
    {X: -1, Y: 0}, // Left
    {X: 1, Y: 0},  // Right
}

current := Point{X: 2, Y: 2}

for _, dir := range directions {
    next := Point{
        X: current.X + dir.X,
        Y: current.Y + dir.Y,
    }

    fmt.Println(next)
}
```



# MODULES

## strconv

A lot of those methods are used in the "CONVERTIONS" section.

```go
strconv.ParseInt("123", 10, 64) // string -> int64
strconv.ParseInt("1010", 2, 64) // string -> int64 (binary)
strconv.ParseInt("FF", 16, 64) // string -> int64 (hexadecimal)
strconv.ParseFloat("3.14", 64) // string -> float64

strconv.Itoa(123) // int -> string "123"
strconv.Atoi("123") // string -> int 123
```

## math

```go
import "math"

math.Abs(-5.0) // Absolute value
math.Max(10.0, 20.0) // Find the maximum of two numbers
math.Min(10.0, 20.0) // Find the minimum of two numbers
math.Sqrt(25.0) // Square root
math.Pow(2.0, 3.0) // Power
math.Floor(3.8) // Round down = 3
math.Ceil(3.2) // Round up = 4
```

## sort

```go
import "sort"

// DESC Sort a slice according to the values in a map
sort.Slice(keys, func(i, j int) bool {
    return scores[keys[i]] > scores[keys[j]]
})
```

```go
scores := map[string]int{
    "Alice": 12,
    "Bob":   25,
    "Claire": 18,
}

keys := make([]string, 0, len(scores))
for key := range scores {
    keys = append(keys, key)
}

sort.Slice(keys, func(i, j int) bool {
    return scores[keys[i]] > scores[keys[j]]
})
```

| Function | Usage |
| ---------|-------|
| sort.Ints(slice) | Sort a slice of int |
| sorts.Strings(slice) | Sort a slice of string |
| sort.Float64s(slice) | Sort a slice of float64 |
| sort.Reverse(sort.Ints(slice)) | Sort a slice of int in reverse order |
| sort.Slice(slice, func(i, j int) bool { return slice[i] < slice[j] }) | Sort a slice of any type with a custom comparison function |
| sort.SliceStable(slice, func(i, j int) bool { return slice[i] < slice[j] }) | Sort a slice of any type with a custom comparison function and keep the order of equal elements |
| sort.SearchInts(slice, value) | Search for a value in a sorted slice of int |
| sort.SearchStrings(slice, value) | Search for a value in a sorted slice of string |
| sort.Search(n int, func(i int) bool { return slice[i] >= value }) | Search for a value in a sorted slice of any type with a custom comparison function |

## hex

| Function | Usage |
| ---------|-------|
| hex.EncodeToString([]byte) | Convert a byte slice to a hexadecimal string |
| hex.DecodeString(string) | Convert a hexadecimal string to a byte slice |
| hex.Encode([]byte, []byte) | Convert a byte slice to a hexadecimal byte slice |
| hex.Decode([]byte, []byte) | Convert a hexadecimal byte slice to a byte slice |


---

# BASIC THINGS

## Variables

```go
var name = "Hello, World!"

name2 := "Hello, World!"
```

## If else

```go
if number > 10 {
    fmt.Println("Grand")
} else if number == 10 {
    fmt.Println("Égal à 10")
} else {
    fmt.Println("Petit")
}
```

```go
if value := 42; value > 10 {
    fmt.Println("Supérieur à 10")
}
```

## For loop

```go
for i := 0; i < 10; i++ {
    fmt.Println(i)
}
```

```go
// Search inside a slice = dunamic array
numbers := []int{10, 20, 30, 40}

for index, value := range numbers {
    fmt.Println(index, value)
}
```

```go
for _, value := range numbers {
    fmt.Println(value)
}
// _ is used to ignore the index
```

```go
// Infinite loop
for {

}
```

## While

```go
for index > 1000 {
    //
}
```

## Functions

```go
func add(a int, b int) int {
    return a + b
}
```

```go
func add(a, b int) int {
    return a + b
}
```

```go
func divide(a, b int) (int, error) {
    if b == 0 {
        return 0, fmt.Errorf("division par zéro")
    }

    return a / b, nil
}
result, err := divide(10, 2)
if err != nil {
    fmt.Println(err)
    return
}
fmt.Println(result) // 5
```

## Print

```go
import fmt
fmt.Println("Hello, World!") // Print with a new line
fmt.Printf("Hello, %s!\n", name) // Print with formatting
```

Formatting table:
| Format | Description |
|--------|-------------|
| %d | Integer |
| %f | Float |
| %s | String |
| %q | Quoted string |
| %c | Character |

---

# SPECIFICS

## Manhattan distance

```go
func manhattanDistance(x1, y1, x2, y2 int) int {
    return abs(x1-x2) + abs(y1-y2)
}
func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}
```

With Point structure:

```go
type Point struct {
    X int
    Y int
}

func manhattanDistance(a, b Point) int {
    return abs(a.X-b.X) + abs(a.Y-b.Y)
}
func abs(x int) int {
    if x < 0 {
        return -x
    }
    return x
}
```

## is Palindrome

```go
func isPalindrome(s string) bool {
    for i := 0; i < len(s)/2; i++ {
        if s[i] != s[len(s)-1-i] {
            return false
        }
    }
    return true
}
```

## MD5 hash

```go
// data = []byte
dataStr := string(data)
index := 0

// toHash = string
hash := md5.Sum([]byte(toHash))
hashStr := hex.EncodeToString(hash[:])
```
