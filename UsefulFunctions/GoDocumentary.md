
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
    - [Calculate occurences of each character in a string (When you don't want to find the max occurence)](#calculate-occurences-of-each-character-in-a-string-when-you-dont-want-to-find-the-max-occurence)
  - [Runes : Grid = \[\]string or \[\]\[\]rune](#runes--grid--string-or-rune)
    - [DeepCopy of a \[\]\[\]rune and a \[\]\[\]\[\]rune](#deepcopy-of-a-rune-and-a-rune)
    - [GetRune(grid \[\]\[\]rune, x, y int) - Check if out of bounds](#getrunegrid-rune-x-y-int---check-if-out-of-bounds)
    - [Exploring a rune](#exploring-a-rune)
  - [Maps = Hash tables](#maps--hash-tables)
    - [Get the key of the maximum value in a map](#get-the-key-of-the-maximum-value-in-a-map)
    - [To check visited elements](#to-check-visited-elements)
  - [Strings](#strings)
    - [Reverse a string](#reverse-a-string)
    - [Check whether a periodic sequence of a given length exists in a string](#check-whether-a-periodic-sequence-of-a-given-length-exists-in-a-string)
    - [Find the character in the initial string](#find-the-character-in-the-initial-string)
  - [Struct](#struct)
    - [Point](#point)
      - [Directions](#directions)
      - [Transform a \[\]Point into a string](#transform-a-point-into-a-string)
    - [LinkedList](#linkedlist)
    - [DoublyLinkedList](#doublylinkedlist)
      - [Circular DoublyLinkedList](#circular-doublylinkedlist)
    - [Heap](#heap)
      - [PriorityQueue](#priorityqueue)
- [MODULES](#modules)
  - [strconv](#strconv)
  - [math](#math)
  - [regex](#regex)
  - [sort](#sort)
  - [hex](#hex)
  - [big.Rat](#bigrat)
- [BASIC THINGS](#basic-things)
  - [Variables](#variables)
  - [If else](#if-else)
  - [For loop](#for-loop)
  - [While](#while)
  - [Functions](#functions)
    - [Recursive function](#recursive-function)
      - [Using pointers to avoid copying values in recursive calls](#using-pointers-to-avoid-copying-values-in-recursive-calls)
  - [Print](#print)
    - [PrintGrid function](#printgrid-function)
  - [Circular indexing: Keeping a calcul between 0 and n-1](#circular-indexing-keeping-a-calcul-between-0-and-n-1)
- [ALGORITHMS](#algorithms)
  - [BFS - Breadth First Search](#bfs---breadth-first-search)
    - [BFS with multiple starting points and distances](#bfs-with-multiple-starting-points-and-distances)
  - [Dijkstra](#dijkstra)
    - [Dijkstra with multiple starting points](#dijkstra-with-multiple-starting-points)
  - [DFS - Depth First Search](#dfs---depth-first-search)
    - [DFS with multiple starting points and distances](#dfs-with-multiple-starting-points-and-distances)
  - [A\*](#a)
    - [Example: 2026/day10 with robots and targets](#example-2026day10-with-robots-and-targets)
- [SPECIFICS](#specifics)
  - [Intervals operations](#intervals-operations)
  - [Transformations on Point : Symmetry, Rotation, Translation](#transformations-on-point--symmetry-rotation-translation)
  - [HasConnection(r rune, dx, dy int) bool](#hasconnectionr-rune-dx-dy-int-bool)
  - [Solve Linear System of Equations](#solve-linear-system-of-equations)
  - [Manhattan distance](#manhattan-distance)
  - [isPalindrome(s string) bool](#ispalindromes-string-bool)
  - [MD5 hash](#md5-hash)
  - [abs(x int)](#absx-int)

# FILE LECTURE

## 1-line file - ReadFile

```go
package main

import (
	"fmt"
	"os"
    "strings"
)

func Part1(data []byte) {
	dataStr := strings.TrimSpace(string(data))

	fmt.Println(dataStr)
}

func Part2(data []byte) {
	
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
    "strings"
)

func Part1(file *os.File) {

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
        line = strings.TrimSpace(line)
		fmt.Println(line)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

}

func Part2(file *os.File) {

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

### Calculate occurences of each character in a string (When you don't want to find the max occurence)

*NB: If you want to find max occurences only, use a map*

Data slice : `waypoints`  
Occurences slice : `occurences` (same length as waypoints)

String to analyze : `dataStr` (from a file for example)

```go
dataStr := strings.TrimSpace(string(data))

waypoints := []string{"r", "o", "y", "g", "b", "v"}
occurences := [6]int{}
for _, letter := range dataStr {
    index := slices.Index(waypoints, string(letter))
    occurences[index]++
}
```

## Runes : Grid = []string or [][]rune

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
grid := [][]rune{}

scanner := bufio.NewScanner(file)
for scanner.Scan() {
    line := scanner.Text()
    line = strings.TrimSpace(line)
    grid = append(grid, []rune(line))
}
if err := scanner.Err(); err != nil {
    panic(err)
}

grid[1][1] = 'X'
```

Grid of 6 lines and 30 columns
```go
grid := make([][]rune, 6)
for i := range grid {
    grid[i] = make([]rune, 50)
}
```

### DeepCopy of a [][]rune and a [][][]rune

```go
func deepCopyRune(grid [][]rune) [][]rune {
	newGrid := make([][]rune, len(grid))
	for i := range grid {
		newGrid[i] = make([]rune, len(grid[i]))
		copy(newGrid[i], grid[i])
	}
	return newGrid
}
```

```go 
func deepCopyRuneXYK(domains [][][]rune) [][][]rune {
	copyDomains := make([][][]rune, len(domains))
	for x := range domains {
		copyDomains[x] = make([][]rune, len(domains[x]))
		for y := range domains[x] {
			copyDomains[x][y] = append([]rune(nil), domains[x][y]...)
		}
	}
	return copyDomains
}
```

### GetRune(grid [][]rune, x, y int) - Check if out of bounds

```go
func GetRune(grid [][]rune, x, y int) (rune, bool) {
	if x < 0 || x >= len(grid) {
		return 0, false
	}
	if y < 0 || y >= len(grid[x]) {
		return 0, false
	}
	return grid[x][y], true
}
```

### Exploring a rune

Find a square marked by `#` in a grid of `.` and `#` characters:
```go
squares := 0
for x, line := range grid {
    for y, char := range line {
        if char == '#' {
            i, j := x+1, y+1
            for i < len(grid) && j < len(line) {
                if grid[x][j] == '#' && grid[i][y] == '#' {
                    if grid[i][j] == '#' {
                        squares++
                    }
                }
                i++
                j++
            }
        }
    }
}
```

Find a rotated square marked by `#` in a grid of `.` and `#` characters:
```go
squares := 0
for x, line := range grid {
    for y := range line {
        rotating := 0
        for x+rotating < len(grid) && y+rotating < len(line) {
            if grid[x][y+rotating] == '#' {
                i, j := x+1, y+1
                for i < len(grid) && j < len(line) {
                    if grid[x+rotating][j] == '#' && i-rotating > x && grid[i-rotating][y] == '#' {
                        if grid[i][j-rotating] == '#' {
                            squares++
                        }
                    }
                    i++
                    j++
                }
            }
            rotating++
        }
    }
}
```

Find a rectangle marked by `#` in a grid of `.` and `#` characters:
```go
for x, line := range grid {
    for y, char := range line {
        if char == '#' {
            i, j := x+1, y+1
            // right #
            for j < len(line) && grid[x][j] != '#' {
                j++
            }
            if j < len(line) && grid[x][j] == '#' {
                // down #
                for i < len(grid) && grid[i][y] != '#' {
                    i++
                }
                if i < len(line) && grid[i][y] == '#' {
                    // bottom right #
                    if grid[i][j] == '#' {
                        squares++
                    }
                    i++
                }
                j++
            }
        }
    }
}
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

| Function | Usage |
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
| strings.Repeat(s, x) | Repeat a string s x times | 

```go
text := "12,34,56"

numbers := strings.Split(text, ",")

fmt.Println(numbers) // [12 34 56]
```

### Reverse a string

```go
func ReverseString(input string) string {
	runes := []rune(input)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}
	return string(runes)
}
```

### Check whether a periodic sequence of a given length exists in a string

```go
func isValidPatternLength(line string, patternLength int, unknown rune) bool {
	pattern := make([]rune, patternLength)
	for i, letter := range []rune(line) {
		patternIndex := i % patternLength
        if letter == unknown{
            continue;
        }
        if pattern[patternIndex] != 0 && pattern[patternIndex] != letter {
            return false
        }
        pattern[patternIndex] = letter
	}
	return true
}
```
To call it, with unknown='?' : `isValidPatternLength("o??v???y", 5, '?')`

### Find the character in the initial string

Suppositions: 
- We have an initial `seed`
- Each step `k` adds `k` characters to the seed, which are the reversed string of `seed[k : k*2+1]`  
- We want to find the character at a given `position` in the final string after many steps.

```go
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
var directions = []Point{
	{X : -1,Y : 0}, // Up
	{X : 1,Y : 0},  // Down
	{X : 0,Y : -1}, // Left
	{X : 0,Y : 1},  // Right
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

#### Transform a []Point into a string

```go
func stateKey(points []Point) string {
	var b strings.Builder
	for _, p := range points {
		b.WriteString(strconv.Itoa(p.X))
		b.WriteByte(',')
		b.WriteString(strconv.Itoa(p.Y))
		b.WriteByte(';')
	}
	return b.String()
}
```

### LinkedList

```go
type Node struct {
    Value int
    Next  *Node
}
type LinkedList struct {
    Head *Node
}

func (list *LinkedList) Append(value int) {
    newNode := &Node{Value: value} // & = create a pointer to the new node
    if list.Head == nil {
        list.Head = newNode
        return
    }
    current := list.Head
    // Go to the end of the list
    for current.Next != nil {
        current = current.Next
    }
    current.Next = newNode
}

func (list *LinkedList) Contains(value int) bool {
    current := list.Head
    for current != nil {
        if current.Value == value {
            return true
        }
        current = current.Next
    }
    return false
}

func (list *LinkedList) Print() {
    current := list.Head
    for current != nil {
        fmt.Println(current.Value)
        current = current.Next
    }
}

func main() {
    list := LinkedList{}

    list.Append(10)
    list.Append(20)
    list.Append(30)

    fmt.Println(list.Contains(20)) // true
    fmt.Println(list.Contains(40)) // false

    list.Print()
}
```

### DoublyLinkedList

```go
type DoublyNode struct {
    Value int
    Next  *DoublyNode
    Prev  *DoublyNode
}
type DoublyLinkedList struct {
    Head *DoublyNode
    Tail *DoublyNode
}

// Append a new node to the end of the list
func (list *DoublyLinkedList) Append(value int) {
    newNode := &DoublyNode{Value: value}
    if list.Head == nil {
        list.Head = newNode
        list.Tail = newNode
        return
    }
    newNode.Prev = list.Tail
    list.Tail.Next = newNode
    list.Tail = newNode
}

// Append a new node to the beginning of the list
func (list *DoublyLinkedList) Prepend(value int) {
    newNode := &DoublyNode{Value: value}
    if list.Head == nil {
        list.Head = newNode
        list.Tail = newNode
        return
    }
    newNode.Next = list.Head
    list.Head.Prev = newNode
    list.Head = newNode
}

func (list *DoublyLinkedList) Contains(value int) bool {
    current := list.Head
    for current != nil {
        if current.Value == value {
            return true
        }
        current = current.Next
    }
    return false
}

func (list *DoublyLinkedList) PrintForward() {
    current := list.Head
    for current != nil {
        fmt.Println(current.Value)
        current = current.Next
    }
}
func (list *DoublyLinkedList) PrintBackward() {
    current := list.Tail

    for current != nil {
        fmt.Println(current.Value)
        current = current.Prev
    }
}
```

```go
func main() {
    list := DoublyLinkedList{}

    list.Append(10)
    list.Append(20)
    list.Append(30)

    list.PrintForward()
    list.PrintBackward()
}
```

#### Circular DoublyLinkedList

Same as DoublyLinkedList but the last node points to the first node and the first node points to the last node.

```go
type DoublyNode struct {
    Value int
    Next  *DoublyNode
    Prev  *DoublyNode
}
type DoublyLinkedList struct {
    Head *DoublyNode
    Tail *DoublyNode
}


// Append a new node to the end of the list
func (list *DoublyLinkedList) Append(value int) {
    newNode := &DoublyNode{Value: value}

    if list.Head == nil {
        list.Head = newNode
        list.Tail = newNode

        newNode.Next = newNode
        newNode.Prev = newNode

        return
    }

    newNode.Prev = list.Tail
    newNode.Next = list.Head

    list.Tail.Next = newNode
    list.Head.Prev = newNode

    list.Tail = newNode
}

// Append a new node to the beginning of the list
func (list *DoublyLinkedList) Prepend(value int) {
    newNode := &DoublyNode{Value: value}

    if list.Head == nil {
        list.Head = newNode
        list.Tail = newNode

        newNode.Next = newNode
        newNode.Prev = newNode

        return
    }

    newNode.Next = list.Head
    newNode.Prev = list.Tail

    list.Head.Prev = newNode
    list.Tail.Next = newNode

    list.Head = newNode
}

func (list *DoublyLinkedList) PrintForward() {
    if list.Head == nil {
        return
    }
    current := list.Head
    for {
        fmt.Println(current.Value)
        current = current.Next
        if current == list.Head {
            break
        }
    }
}
func (list *DoublyLinkedList) PrintBackward() {
    if list.Tail == nil {
        return
    }
    current := list.Tail
    for {
        fmt.Println(current.Value)
        current = current.Prev
        if current == list.Tail {
            break
        }
    }
}
```

```go
func main() {
    list := DoublyLinkedList{}

    list.Append(10)
    list.Append(20)
    list.Append(30)

    list.PrintForward()
    list.PrintBackward()
}
```

**Advantages compared to DoublyLinkedList:**
- You go back to the beginning of the list when you reach the end of the list (and vice versa)
- Move forward: `current = current.Next`
- Move backward: `current = current.Prev`

**Limitations:**
- You can't know if you have reached the end of the list (or the beginning) without keeping a reference to the head (or tail) of the list.  
- You can't know if the list is empty without keeping a reference to the head (or tail) of the list.

### Heap 

```go

package priorityqueue

import "container/heap"

// Item représente un élément de la Priority Queue.
type Item[T any] struct {
    Value    T
    Priority int
    index    int
}

// Internal Heap implementation
type internalHeap[T any] []*Item[T]

func (h internalHeap[T]) Len() int {
    return len(h)
}

// Min-Heap :
func (h internalHeap[T]) Less(i, j int) bool {
    return h[i].Priority < h[j].Priority
}
// Max-Heap :
func (h internalHeap[T]) Less(i, j int) bool {
    return h[i].Priority > h[j].Priority
}

func (h internalHeap[T]) Swap(i, j int) {
    h[i], h[j] = h[j], h[i]
    h[i].index = i
    h[j].index = j
}

func (h *internalHeap[T]) Push(x any) {
    item := x.(*Item[T])
    item.index = len(*h)
    *h = append(*h, item)
}

func (h *internalHeap[T]) Pop() any {
    old := *h
    n := len(old)
    item := old[n-1]
    old[n-1] = nil
    item.index = -1
    *h = old[:n-1]
    return item
}
```

#### PriorityQueue

Uses the type `internalHeap` expressed before

```go
// PriorityQueue is a generic priority queue.
type PriorityQueue[T any] struct {
    items internalHeap[T]
}

// New : creates a new priority queue
func New[T any]() *PriorityQueue[T] {
    pq := &PriorityQueue[T]{
        items: make(internalHeap[T], 0),
    }
    heap.Init(&pq.items)
    return pq
}

// Push: add an element to the priority queue with a given priority.
func (pq *PriorityQueue[T]) Push(value T, priority int) {
    item := &Item[T]{
        Value:    value,
        Priority: priority,
    }
    heap.Push(&pq.items, item)
}

// Pop : removes and returns the element with the highest priority (lowest priority value).
func (pq *PriorityQueue[T]) Pop() (T, bool) {
    var zero T

    if pq.IsEmpty() {
        return zero, false
    }

    item := heap.Pop(&pq.items).(*Item[T])
    return item.Value, true
}

// Peek : returns the element with the highest priority without removing it.
func (pq *PriorityQueue[T]) Peek() (T, bool) {
    var zero T

    if pq.IsEmpty() {
        return zero, false
    }

    return pq.items[0].Value, true
}

// Len : returns the number of elements in the priority queue.
func (pq *PriorityQueue[T]) Len() int {
    return pq.items.Len()
}

// IsEmpty : check if the priority queue is empty.
func (pq *PriorityQueue[T]) IsEmpty() bool {
    return pq.Len() == 0
}

// Update : change the priority of an element in the priority queue.
func (pq *PriorityQueue[T]) Update(item *Item[T], priority int) {
    item.Priority = priority
    heap.Fix(&pq.items, item.index)
}
```

Some usage examples:

```go
func main() {
    pq := priorityqueue.New[string]()

    pq.Push("Go shopping", 3)
    pq.Push("Finish the project", 1)
    pq.Push("Reply to emails", 2)

    fmt.Println("Task number :", pq.Len())

    for !pq.IsEmpty() {
        task, _ := pq.Pop()
        fmt.Println(task)
    }
}
```

# MODULES

## strconv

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

## regex

```go
import "regexp"

re := regexp.MustCompile(`[0-9]+`)
result := re.FindAllString("abc123def456", -1)
fmt.Println(result) // [123 456]
results = re.FindString("abc123def456")
fmt.Println(results) // 123

// Then find the index of the match
index := re.FindStringIndex("abc123def456")
fmt.Println(index) // [3 6] (start and end index of the match)
indexes := re.FindAllStringIndex("abc123def456", -1)
fmt.Println(indexes) // [[3 6] [9 12]] (start and end index of all matches)
```

```go
input := "x=12, y=45, z=78"
re := regexp.MustCompile(`-?[0-9]+`)
numbers := re.FindAllString(input, -1)
fmt.Println(numbers)
// [12 -45 78]

input := "x=12, y=45"
re := regexp.MustCompile(`x=([0-9]+), y=([0-9]+)`)
matches := re.FindStringSubmatch(input)
if matches != nil {
    fmt.Println(matches[1]) // 12
    fmt.Println(matches[2]) // 45
}
```

```go
re := regexp.MustCompile(`[,; ]+`)
parts := re.Split("12,45;78 90", -1)
fmt.Println(parts) // [12 45 78 90]
```

| Function | Usage |
|----------|-------|
| regexp.MustCompile(pattern) | Compile a regular expression and panic if it fails |
| regexp.Compile(pattern) | Compile a regular expression and return an error if it fails |
| regexp.FindString(s) | Find the first match of a regular expression in a string |
| regexp.FindStringIndex(s) | Find the index of the first match of a regular expression in a string |
| regexp.FindAllString(s, -1) | Find all matches of a regular expression in a string |
| regexp.FindAllStringIndex(s, -1) | Find the indexes of all matches of a regular expression in a string |
| regexp.FindStringSubmatch(s) | Find the first match of a regular expression in a string and return the submatches |
| regexp.FindAllStringSubmatch(s, -1) | Find all matches of a regular expression in a string and return the submatches |
| regexp.ReplaceAllString(s, repl) | Replace all matches of a regular expression in a string |
| regexp.Split(s, -1) | Split a string by a regular expression |
| regexp.Match(pattern, b) | Check if a byte slice matches a pattern |
| regexp.MatchString(pattern, s) | Check if a string matches a pattern |

| regex | meaning | example |
|-------|---------|---------|
| `.` | Any character | `a.c` matches `abc`, `a1c`, `a-c`, etc. |
| `[0-9]` | A digit | `7` matches `7` |
| `[a-z]` | A lowercase letter | `g` matches `g` |
| `[A-Z]` | An uppercase letter | `G` matches `G` |
| `[a-zA-Z]` | A letter | `g`, `G` matches `g`, `G` |
| `\d` | A digit | `5` matches `5` |
| `\w` | A letter, digit, or underscore | `abc_12` matches `abc_12` |
| `\s` | A whitespace character | space, tab |
| `+` | One or more times | `a+` matches `a`, `aa`, `aaa`, etc. |
| `*` | Zero or more times | `a*` matches ``, `a`, `aa`, `aaa`, etc. |
| `?` | Zero or one time | | `a?` matches ``, `a` |
| `{n}` | Exactly n times | `[0-9]{3}` matches `123`, `456`, etc. |
| `{n,m}` | Between n and m times | `[0-9]{2,4}` matches `12`, `123`, `1234`, etc. |
| `^` | Start of string | `^abc` matches `abc` at the start of a string |
| `$` | End of string | `abc$` matches `abc` at the end of a string |
| `\|` | Logical OR | `chat\|chien` matches `chat` or `chien` |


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
| sort.Strings(slice) | Sort a slice of string |
| sort.Float64s(slice) | Sort a slice of float64 |
| sort.Reverse(sort.Ints(slice)) | Sort a slice of int in reverse order |
| sort.Slice(slice, func(i, j int) bool { return slice[i] < slice[j] }) | Sort a slice of any type with a custom comparison function |
| sort.SliceStable(slice, func(i, j int) bool { return slice[i] < slice[j] }) | Sort a slice of any type with a custom comparison function and keep the order of equal elements |
| sort.SearchInts(slice, value) | Search for a value in a sorted slice of int |
| sort.SearchStrings(slice, value) | Search for a value in a sorted slice of string |
| sort.Search(n int, func(i int) bool { return slice[i] >= value }) | Search for a value in a sorted slice of any type with a custom comparison function |

## hex

| Function | Usage |
| ---------|-------|
| hex.EncodeToString([]byte) | Convert a byte slice to a hexadecimal string |
| hex.DecodeString(string) | Convert a hexadecimal string to a byte slice |
| hex.Encode([]byte, []byte) | Convert a byte slice to a hexadecimal byte slice |
| hex.Decode([]byte, []byte) | Convert a hexadecimal byte slice to a byte slice |

## big.Rat

**big.Rat** : A rational number type in Go's math/big package. It represents a rational number as a fraction of two integers, with an exact representation. It is used for precise arithmetic with rational numbers, avoiding floating-point inaccuracies.


```go
a := new(big.Rat).SetFrac64(1, 10)
b := new(big.Rat).SetFrac64(2, 10)

result := new(big.Rat).Add(a, b)
fmt.Println(result.RatString()) // 3/10
```

| Function | Usage |
| ---------|-------|
| new(big.Rat) | Create a new big.Rat |
| SetFrac64(num, denom int64) | Set the value of a big.Rat to a fraction |
| Add(x, y *big.Rat) | Add two big.Rat numbers |
| Sub(x, y *big.Rat) | Subtract two big.Rat numbers |
| Mul(x, y *big.Rat) | Multiply two big.Rat numbers |
| Quo(x, y *big.Rat) | Divide two big.Rat numbers |
| Cmp(x, y *big.Rat) | Compare two big.Rat numbers |
| Sign() | Return the sign of a big.Rat (-1, 0, 1) |
| isInt() | Check if a big.Rat is an integer |
| RatString() | Return the string representation of a big.Rat |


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
//equivalent to:
for i := range 10{
    fmt.Println(i)
}
```

```go
for i := len(allOp)-1; i >= 0 ; i --{
    fmt.Println(allOp[i])
}
//equivalent to:
for _, a := range slices.Backward(allOp) {
    fmt.Println(a)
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

### Recursive function

```go
func factorial(n int) int {
    if n == 0 {
        return 1
    }
    return n * factorial(n-1)
}
```

```go
func fibonacci(n int) int {
    if n <= 1 {
        return n
    }
    return fibonacci(n-1) + fibonacci(n-2)
}

func FibonacciParam(a int, b int, n int) int {
    if n == 0 {
        return a
    }
    return FibonacciParam(b, a+b, n-1)
}
```

#### Using pointers to avoid copying values in recursive calls

```go
func AddOne(n *int) {
    *n = *n + 1
}

func main() {
    number := 5
    AddOne(&number)
    fmt.Println(number) // 6
}
```

**2026 - Day 5:**   
Parsing using `parseString` of a line to calculate possible values recursively and sum them up.  
**sum as a pointer** to avoid returning it and to avoid copying it at each recursive call.
```go
func BetterRecursive(instrs []string, calcul int, visited map[int]bool, sum *int) {
	for i := range len(instrs) {
		newCalc := parseString(instrs[i], calcul)
		if newCalc > 9999 {
			continue
		}
		if visited[newCalc] {
			continue
		}
		visited[newCalc] = true
		*sum += newCalc
		BetterRecursive(instrs, newCalc, visited, sum)
	}
}

func BetterPart2(data []byte) {
	dataStr := strings.TrimSpace(string(data))
	instrs := strings.Fields(dataStr)

	sum := 0
	visited := make(map[int]bool)
	visited[0] = true

	BetterRecursive(instrs, 0, visited, &sum)

	fmt.Println(sum)
}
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

### PrintGrid function

```go
func PrintGrid(grid [][]rune) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
}
```

## Circular indexing: Keeping a calcul between 0 and n-1

If the `newIndex` must be between 0 and n-1 *(indexes of a slice of len n)*, the following code:  
*considering n>0 and x in \[0,n]*

```go
if currentpos - x < 0{ 
    newIndex = currentpos - x + n
} else{
    newIndex = currentpos - x
}
```
can be simplified to:

```go
newIndex = (currentpos - x + n) % n
```

---

# ALGORITHMS

## BFS - Breadth First Search

```go
func BFS(graph map[int][]int, start int) map[int]int {
    // Map: key = node, value = distance from start
    distances := make(map[int]int)

    queue := []int{start}
    distances[start] = 0

    for len(queue) > 0 {
        current := queue[0]
        queue = queue[1:]

        fmt.Println(current, "distance:", distances[current])

        for _, neighbor := range graph[current] {
            // If the neighbor has not been visited yet
            if _, visited := distances[neighbor]; !visited {
                distances[neighbor] = distances[current] + 1
                queue = append(queue, neighbor)
            }
        }
    }

    return distances
}
```

### BFS with multiple starting points and distances

```go
func BFS(m map[int][]int, starts []int) map[int][]int {
    // Map: key = node, value = slice of distances from each start
	distances := make(map[int][]int)

	for _, start := range starts {

		queue := []int{start}
        visited := map[int]int{start: 0,}

		for len(queue) > 0 {
			current := queue[0]
			queue = queue[1:]

            dist := visited[current]
			distances[current] = append(distances[current], dist)

			for _, neighbor := range m[current] {
				if _, exists := visited[neighbor]; !exists {
					visited[neighbor] = dist + 1
					queue = append(queue, neighbor)
				}
			}
		}
	}

	return distances
}
```

## Dijkstra

```go
type Item struct {
	Node     int
	Distance int64
}
type PriorityQueue []Item

func (pq PriorityQueue) Len() int {
	return len(pq)
}
func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Distance < pq[j].Distance
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Item))
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func Dijkstra(graph Graph, start int) []int64 {
	distances := make([]int64, len(graph))
	for i := range distances {
		distances[i] = INF
	}
	distances[start] = 0

	pq := &PriorityQueue{{start, 0}}
	heap.Init(pq)

	for pq.Len() > 0 {
		current := heap.Pop(pq).(Item)
		if current.Distance > distances[current.Node] {
			continue
		}
		for _, neighbor := range graph[current.Node] {
			newDistance := current.Distance + neighbor.Weigth
			if newDistance < distances[neighbor.To] {
				distances[neighbor.To] = newDistance
				heap.Push(pq, Item{neighbor.To, newDistance})
			}
		}
	}
	return distances
}
```

### Dijkstra with multiple starting points





## DFS - Depth First Search

```go
func DFS(graph map[int][]int, start int) map[int]int {
    distances := make(map[int]int)

    var dfs func(node, dist int)
    dfs = func(node, dist int) {
        distances[node] = dist

        for _, neighbor := range graph[node] {
            if _, visited := distances[neighbor]; !visited {
                dfs(neighbor, dist+1)
            }
        }
    }
    dfs(start, 0)

    return distances
}
```

### DFS with multiple starting points and distances

```go

func DFS(graph map[int][]int, starts []int) map[int][]int {
    distances := make(map[int][]int)

    for _, start := range starts {
        visited := make(map[int]int)

        var dfs func(node, dist int)
        dfs = func(node, dist int) {
            visited[node] = dist
            distances[node] = append(distances[node], dist)

            for _, neighbor := range graph[node] {
                if _, exists := visited[neighbor]; !exists {
                    dfs(neighbor, dist+1)
                }
            }
        }
        dfs(start, 0)
    }

    return distances
}
```

## A* 

A* is a pathfinding algorithm that finds the shortest path between two states. It uses a heuristic to estimate the cost from the current state to the goal state, allowing it to prioritize exploring states that are more likely to lead to the goal.  
In the algorithm above, `G` is the cost from the start node to the current node, and `H` is the heuristic cost to the goal. The priority queue is used to explore nodes with the lowest total cost (`G + H`) first.  

**A\* Algorithm Implementation:**

```go
// import "container/heap"

// Node represents a state explored by A*.
type Node[S comparable] struct {
    State S
    G     int // Cost from the start node to this node
    H     int // Heuristic cost to the goal
    Index int // Index of the node in the priority queue
}

// PriorityQueue implements a min-heap.
type PriorityQueue[S comparable] []*Node[S]

func (pq PriorityQueue[S]) Len() int {
    return len(pq)
}
func (pq PriorityQueue[S]) Less(i, j int) bool {
    fi := pq[i].G + pq[i].H
    fj := pq[j].G + pq[j].H
    if fi == fj {
        return pq[i].H < pq[j].H
    }
    return fi < fj
}
func (pq PriorityQueue[S]) Swap(i, j int) {
    pq[i], pq[j] = pq[j], pq[i]
    pq[i].Index = i
    pq[j].Index = j
}
func (pq *PriorityQueue[S]) Push(x any) {
    node := x.(*Node[S])
    node.Index = len(*pq)
    *pq = append(*pq, node)
}
func (pq *PriorityQueue[S]) Pop() any {
    old := *pq
    n := len(old)
    node := old[n-1]
    old[n-1] = nil
    node.Index = -1
    *pq = old[:n-1]
    return node
}

// Neighbor represents a reachable state and its transition cost.
type Neighbor[S comparable] struct {
    State S
    Cost  int
}

/* AStar searches for the shortest path between two states.
start: initial state
isGoal: returns true when the goal is reached
neighbors: returns reachable states and transition costs
heuristic: estimates the remaining cost to the goal
Returns the optimal cost and whether a solution was found. */
func AStar[S comparable](start S, isGoal func(S) bool, neighbors func(S) []Neighbor[S], heuristic func(S) int,) (int, bool) {
    pq := &PriorityQueue[S]{}
    heap.Init(pq)
    startNode := &Node[S]{State: start,G: 0,H: heuristic(start)}
    heap.Push(pq, startNode)

    bestCost := make(map[S]int)
    bestCost[start] = 0

    for pq.Len() > 0 {
        current := heap.Pop(pq).(*Node[S])

        // Ignore outdated entries.
        if best, exists := bestCost[current.State]; !exists || best != current.G {
            continue
        }

        // Goal reached.
        if isGoal(current.State) {
            return current.G, true
        }

        for _, neighbor := range neighbors(current.State) {
            if neighbor.Cost < 0 {
                continue
            }
            newG := current.G + neighbor.Cost
            if oldG, exists := bestCost[neighbor.State]; exists && oldG <= newG {
                continue
            }

            bestCost[neighbor.State] = newG

            node := &Node[S]{State: neighbor.State,G: newG,H: heuristic(neighbor.State)}
            heap.Push(pq, node)
        }
    }

    return -1, false
}
```

**Usage to find a path in a grid:**  
```go
type Point struct {
    X int
    Y int
}
func heuristic(a, b Point) int {
    // Manhattan distance
    dx := a.X - b.X
    dy := a.Y - b.Y
    if dx < 0 {
        dx = -dx
    }
    if dy < 0 {
        dy = -dy
    }
    return dx + dy
}
func getNeighbors(grid [][]rune,current Point,) []astar.Neighbor[Point] {

    directions := []Point{
        {-1, 0},
        {1, 0},
        {0, -1},
        {0, 1},
    }

    var result []astar.Neighbor[Point]

    for _, dir := range directions {
        next := Point{current.X + dir.X,current.Y + dir.Y,}
        if next.X < 0 || next.X >= len(grid) {
            continue
        }
        if next.Y < 0 || next.Y >= len(grid[next.X]) {
            continue
        }
        if grid[next.X][next.Y] == '#' {
            continue
        }
        result = append(result, astar.Neighbor[Point]{State: next,Cost:  1})
    }
    return result
}

start := Point{0, 0}
goal := Point{5, 8}
cost, found := astar.AStar(
    start,
    // Goal-checking function
    func(p Point) bool {
        return p == goal
    },
    // Neighbor-generating function
    func(p Point) []astar.Neighbor[Point] {
        return getNeighbors(grid, p)
    },
    // Heuristic function
    func(p Point) int {
        return heuristic(p, goal)
    },
)
if found {
    fmt.Println("Shortest path:", cost)
} else {
    fmt.Println("No path found")
}
```


### Example: 2026/day10 with robots and targets

Below is defined the Heap for A*, its heuristic and a calculation of the distances of robots from there initial positions to the target positions.  
The heuristic is based on the max distance that a robot need to compute to reach its target position.  
An example of usage is the `2026/day10` problem where robots are represented by `@` and targets by `S`.

```go
type AStarNode struct {
	robots []Point
	dist   int
	h      int
	key    string
}

type PriorityQueue []AStarNode

func (pq PriorityQueue) Len() int {
	return len(pq)
}
func (pq PriorityQueue) Less(i, j int) bool {
	fi := pq[i].dist + pq[i].h
	fj := pq[j].dist + pq[j].h

	if fi == fj {
		return pq[i].h < pq[j].h
	}

	return fi < fj
}
func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}
func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(AStarNode))
}
func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[:n-1]
	return item
}

func heuristic(robots []Point, distances [][][]int) int {
	maxDist := 0
	for i, robot := range robots {
		dist := distances[i][robot.X][robot.Y]
		if dist == -1 {
			return -1
		}
		if dist > maxDist {
			maxDist = dist
		}
	}
	return maxDist
}

func calculateDistances(grid [][]rune, start Point) [][]int {
	distances := make([][]int, len(grid))
	for i := range grid {
		distances[i] = make([]int, len(grid[i]))
		for j := range distances[i] {
			distances[i][j] = -1
		}
	}
	queue := []Point{start}
	distances[start.X][start.Y] = 0
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		for _, dir := range directions {
			next := Point{current.X + dir.X, current.Y + dir.Y}
			elt, exists := GetRune(grid, next.X, next.Y)
			if !exists || (elt != '.' && elt != 'S' && elt != '@') {
				continue
			}
			if distances[next.X][next.Y] != -1 {
				continue
			}
			distances[next.X][next.Y] = distances[current.X][current.Y] + 1
			queue = append(queue, next)
		}
	}
	return distances
}

func AStar(grid [][]rune, robotPoints []Point, sPoints []Point) int {
	// Already at destination
	if slices.Equal(robotPoints, sPoints) {
		return 0
	}

	// Precompute distances for each robot
	distances := make([][][]int, len(sPoints))
	for i, target := range sPoints {
		distances[i] = calculateDistances(grid, target)
	}
	// Initial heuristic
	initialH := heuristic(robotPoints, distances)
	if initialH == -1 {
		return -1
	}

	// Initialize priority queue
	pq := &PriorityQueue{}
	heap.Init(pq)
	initialKey := stateKey(robotPoints)
	heap.Push(pq, AStarNode{robots: robotPoints, dist: 0, h: initialH, key: initialKey})

	// Best known distance for each state
	visited := make(map[string]int)
	visited[initialKey] = 0

	for pq.Len() > 0 {
		current := heap.Pop(pq).(AStarNode)

		// Ignore outdated entries
		if best, exists := visited[current.key]; !exists || best != current.dist {
			continue
		}
		// Goal reached
		if slices.Equal(current.robots, sPoints) {
			return current.dist
		}

		// Explore all possible directions
		for _, dir := range directions {
			possibleNext := make([]Point, 0, len(current.robots))
			isDifferent := false
			for _, point := range current.robots {
				next := Point{point.X + dir.X, point.Y + dir.Y}
				elt, exists := GetRune(grid, next.X, next.Y)
				if exists && (elt == '.' || elt == 'S' || elt == '@') {
					possibleNext = append(possibleNext, next)
					isDifferent = true
				} else {
					possibleNext = append(possibleNext, point)
				}
			}
			// No robot moved
			if !isDifferent {
				continue
			}
			key := stateKey(possibleNext)
			newDist := current.dist + 1
			// Ignore states already reached with a better cost
			if oldDist, exists := visited[key]; exists && oldDist <= newDist {
				continue
			}
			// Calculate heuristic
			h := heuristic(possibleNext, distances)
			if h == -1 {
				continue
			}
			visited[key] = newDist

			heap.Push(pq, AStarNode{robots: possibleNext, dist: newDist, h: h, key: key})
		}
	}
	return -1
}
```

--- 
# SPECIFICS

## Intervals operations

```go
type Interval struct {
	Min int64
	Max int64
}

const (
	minInt64 = -1 << 63
	maxInt64 = 1<<63 - 1
)

func MergeIntervals(values []Interval) []Interval {
	if len(values) == 0 {
		return nil
	}
	sort.Slice(values, func(i, j int) bool {
		return values[i].Min < values[j].Min
	})

	result := []Interval{values[0]}
	for _, current := range values[1:] {
		last := &result[len(result)-1]
		// Merge intervals
		adjacent := last.Max != maxInt64 && current.Min == last.Max+1
		if current.Min <= last.Max || adjacent {
			if current.Max > last.Max {
				last.Max = current.Max
			}
		} else {
			result = append(result, current)
		}
	}
	return result
}

func Intersection(a, b Interval) (Interval, bool) {
	result := Interval{max(a.Min, b.Min), min(a.Max, b.Max)}
	return result, result.Min <= result.Max
}
```

## Transformations on Point : Symmetry, Rotation, Translation

```go
type Point struct {
    X int
    Y int
}

type Transform func(x, y int) (int, int)

func FindTransform(p1, p2, p3 Point, q1, q2, q3 Point) Transform {
	transforms := []Transform{
		func(x, y int) (int, int) { return x, y },   //id
		func(x, y int) (int, int) { return -y, x },  //rotate 90°
		func(x, y int) (int, int) { return -x, -y }, //rotate 180°
		func(x, y int) (int, int) { return y, -x },  //rotate 270°
		func(x, y int) (int, int) { return -x, y },  //symmetry X
		func(x, y int) (int, int) { return x, -y },  //symmetry Y
		func(x, y int) (int, int) { return y, x },   //symmetry diag
		func(x, y int) (int, int) { return -y, -x }, //symmetry other diag
	}

	dx2, dy2 := p2.X-p1.X, p2.Y-p1.Y // Diff btw 2 & 1 of the basic ones
	dx3, dy3 := p3.X-p1.X, p3.Y-p1.Y // Diff btw 3 & 1 of the basic ones

	wx2, wy2 := q2.X-q1.X, q2.Y-q1.Y // Diff btw 2 & 1 of the researched one
	wx3, wy3 := q3.X-q1.X, q3.Y-q1.Y // Diff btw 3 & 1 of the researched one

	for _, transform := range transforms {
		// next transformation
		tx2, ty2 := transform(dx2, dy2)
		tx3, ty3 := transform(dx3, dy3)

		// Do t and w match ?
		if tx2 == wx2 && ty2 == wy2 && tx3 == wx3 && ty3 == wy3 {
			return transform
		}
	}

	panic("No valid transformation found")
}
```

To call this function:
```go
func main(){
    // Example usage
    // grid = original points, coordId123 = transformed points
    grid := []Point{{27, 36}, {9, 7}, {36, 31}}
    coordId123 := []Point{{47, 30}, {29, 59}, {56, 35}}

    transform := FindTransform(grid[1], grid[2], grid[3], coordId123[0], coordId123[1], coordId123[2])

    // p = Point to transform, resultX and resultY = transformed coordinates
	p := Point{X: 9, Y: 22}
	rx, ry := transform(p.X-grid[1].X, p.Y-grid[1].Y)
	resultX := rx + coordId123[0].X
	resultY := ry + coordId123[0].Y
}
```

## HasConnection(r rune, dx, dy int) bool

Check the connection between two points in a grid based on the character at the first point and the direction to the second point.

```go
func HasConnection(r rune, dx, dy int) bool {
	switch r {
	case '|':
		return dx != 0
	case '-':
		return dy != 0
	case 'F':
		return (dx == 1 && dy == 0) || (dx == 0 && dy == 1)
	case '7':
		return (dx == 1 && dy == 0) || (dx == 0 && dy == -1)
	case 'L':
		return (dx == -1 && dy == 0) || (dx == 0 && dy == 1)
	case 'J':
		return (dx == -1 && dy == 0) || (dx == 0 && dy == -1)
	}
	return false
}
```

## Solve Linear System of Equations

```go
type Equation struct {
	Coeffs map[string]int
	X      int
	Y      int
}

func SolveLinearSystem(equations []Equation) (map[string]Point, error) {
	// Pick every point in the system
	variableSet := make(map[string]bool)
	for _, eq := range equations {
		for name := range eq.Coeffs {
			variableSet[name] = true
		}
	}

	// Sort variables for consistent ordering
	variables := make([]string, 0, len(variableSet))
	for name := range variableSet {
		variables = append(variables, name)
	}
	sort.Strings(variables)

	// Number of variables to solve for and equations
	n := len(variables)
	m := len(equations)

	// Augmented matrix construction:
	// n coefficient columns + 2 result columns
	matrix := make([][]*big.Rat, m)
	for i, eq := range equations {
		matrix[i] = make([]*big.Rat, n+2)

		for j, name := range variables {
			matrix[i][j] = new(big.Rat).SetInt(big.NewInt(int64(eq.Coeffs[name])))
		}

		matrix[i][n] = new(big.Rat).SetInt(big.NewInt(int64(eq.X)))
		matrix[i][n+1] = new(big.Rat).SetInt(big.NewInt(int64(eq.Y)))
	}

	// Gauss-Jordan elimination
	pivotRows := make(map[int]int)
	pivotRow := 0

	for col := 0; col < n && pivotRow < m; col++ {
		// Search for a non-zero pivot in the current column
		selected := -1

		for row := pivotRow; row < m; row++ {
			if matrix[row][col].Sign() != 0 {
				selected = row
				break
			}
		}

		if selected == -1 {
			continue
		}

		// Exchange the rows
		matrix[pivotRow], matrix[selected] = matrix[selected], matrix[pivotRow]

		// Normalization of the pivot row
		pivot := new(big.Rat).Set(matrix[pivotRow][col])
		for j := 0; j < n+2; j++ {
			matrix[pivotRow][j].Quo(matrix[pivotRow][j], pivot)
		}

		// Elimination in all other rows
		for row := range m {
			if row == pivotRow {
				continue
			}
			// Factor to eliminate the current column
			factor := new(big.Rat).Set(matrix[row][col])
			if factor.Sign() == 0 {
				continue
			}
			// Subtract factor * pivotRow from the current row
			for j := 0; j < n+2; j++ {
				tmp := new(big.Rat).Mul(factor, matrix[pivotRow][j])

				matrix[row][j].Sub(matrix[row][j], tmp)
			}
		}

		pivotRows[col] = pivotRow
		pivotRow++
	}

	// Contradiction check: if a row has all zero coefficients but non-zero results, the system is inconsistent
	for row := range m {
		allZero := true

		for col := range n {
			if matrix[row][col].Sign() != 0 {
				allZero = false
				break
			}
		}

		if allZero && (matrix[row][n].Sign() != 0 || matrix[row][n+1].Sign() != 0) {
			return nil, fmt.Errorf("Inconsistent system: row %d has all zero coefficients but non-zero results", row)
		}
	}

	// Coordinates extraction for determined variables
	points := make(map[string]Point)

	// Identify pivoted columns to determine which variables are free and which are determined
	pivotedCols := make(map[int]bool)
	for col := range pivotRows {
		pivotedCols[col] = true
	}

	for col, row := range pivotRows {
		// Check if all free variables in this row are zero; if not, the variable is not determined
		determined := true
		for freeCol := range n {
			if !pivotedCols[freeCol] && matrix[row][freeCol].Sign() != 0 {
				determined = false
				break
			}
		}
		if !determined {
			continue
		}

		// If the variable is determined, extract its coordinates
		x := matrix[row][n]
		y := matrix[row][n+1]

		// Check if x and y are integers
		if !x.IsInt() || !y.IsInt() {
			// fmt.Printf("FRACTION %s = (%s, %s)\n",variables[col], x.RatString(), y.RatString(),)
			continue
		}

		// Check int limits
		xi := x.Num().Int64()
		yi := y.Num().Int64()
		if int64(int(xi)) != xi || int64(int(yi)) != yi {
			return nil, fmt.Errorf("Value out of int range for variable %s: (%d, %d)", variables[col], xi, yi)
		}

		points[variables[col]] = Point{
			X: int(xi),
			Y: int(yi),
		}
	}

	return points, nil
}
```

To call this function:
```go

func main() {
    var equations []Equation
    equations = append(equations, Equation{
        Coeffs: map[string]int{"A": 1, "B": 1},
        X:      100,
        Y:      50,
    }) // A + B = (100, 50)
    equations = append(equations, Equation{
        Coeffs: map[string]int{"A": 1, "B": -1},
        X:      20,
        Y:      10,
    }) // A - B = (20, 10)

	points, err := SolveLinearSystem(equations)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Solution:")
	for variable, point := range points {
		fmt.Printf("%s = (%d, %d)\n", variable, point.X, point.Y,)
	}
}
```

> **big.Rat** : A rational number type in Go's math/big package. It represents a rational number as a fraction of two integers, with an exact representation. It is used for precise arithmetic with rational numbers, avoiding floating-point inaccuracies.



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

## isPalindrome(s string) bool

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

## abs(x int)

```go
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
```

