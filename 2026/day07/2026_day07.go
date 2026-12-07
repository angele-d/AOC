package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

type Point struct {
	X int
	Y int
}

type between struct {
	letter1 string
	letter2 string
}

type from struct {
	X          int
	Y          int
	letterFrom string
}

func Part1(file *os.File) {

	posLetters := make(map[string]Point)

	fromToComputeAfter := make(map[string]from)
	betweenToComputeAfter := make(map[string]between)

	re := regexp.MustCompile(`-*[0-9]+`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		splitSpace := strings.Fields(line)
		letter := splitSpace[0]

		if strings.Contains(line, "at") {
			result := re.FindAllString(line, -1)
			x, _ := strconv.Atoi(result[0])
			y, _ := strconv.Atoi(result[1])
			point := Point{x, y}
			posLetters[letter] = point
		} else if strings.Contains(line, "from") {
			result := re.FindAllString(line, -1)
			x, _ := strconv.Atoi(result[0])
			y, _ := strconv.Atoi(result[1])
			fromLetter := splitSpace[len(splitSpace)-1]
			if p, exists := posLetters[fromLetter]; exists {
				x += p.X
				y += p.Y
				posLetters[letter] = Point{x, y}
			} else {
				fr := from{x, y, fromLetter}
				fromToComputeAfter[letter] = fr
			}
		} else if strings.Contains(line, "between") {
			bet1Letter := splitSpace[3]
			bet2Letter := splitSpace[5]
			p1, exists1 := posLetters[bet1Letter]
			p2, exists2 := posLetters[bet2Letter]
			if exists1 && exists2 {
				x1 := p1.X
				y1 := p1.Y
				x2 := p2.X
				y2 := p2.Y
				p := Point{0, 0}
				p.X = min(x1, x2) + abs(x1-x2)/2
				p.Y = min(y1, y2) + abs(y1-y2)/2
				posLetters[letter] = p
			} else {
				bet := between{bet1Letter, bet2Letter}
				betweenToComputeAfter[letter] = bet
			}
		} else {
			panic("problem")
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	queue := []string{"SHOVEL"}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if instrs, exists := fromToComputeAfter[current]; exists {
			if coords, existsLetter := posLetters[instrs.letterFrom]; existsLetter {
				x := coords.X + fromToComputeAfter[current].X
				y := coords.Y + fromToComputeAfter[current].Y
				posLetters[current] = Point{x, y}
			} else {
				queue = append(queue, instrs.letterFrom)
				queue = append(queue, current)
			}
		} else if instrs, exists := betweenToComputeAfter[current]; exists {
			if p1, existsLetter1 := posLetters[instrs.letter1]; existsLetter1 {
				if p2, existsLetter2 := posLetters[instrs.letter2]; existsLetter2 {
					x1 := p1.X
					y1 := p1.Y
					x2 := p2.X
					y2 := p2.Y
					p := Point{0, 0}
					p.X = min(x1, x2) + abs(x1-x2)/2
					p.Y = min(y1, y2) + abs(y1-y2)/2
					posLetters[current] = p
				} else {
					queue = append(queue, instrs.letter2)
					queue = append(queue, current)
				}
			} else {
				if _, existsLetter2 := posLetters[instrs.letter2]; !existsLetter2 {
					queue = append(queue, instrs.letter2)
				}
				queue = append(queue, instrs.letter1)
				queue = append(queue, current)
			}
		}
	}

	result := posLetters["SHOVEL"]
	fmt.Printf("%d,%d\n", result.X, result.Y)
}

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

func Part2(file *os.File) {

	var equations []Equation

	re := regexp.MustCompile(`-*[0-9]+`)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		splitSpace := strings.Fields(line)
		letter := splitSpace[0]

		if strings.Contains(line, "at") {
			result := re.FindAllString(line, -1)
			x, _ := strconv.Atoi(result[0])
			y, _ := strconv.Atoi(result[1])

			equations = append(equations, Equation{Coeffs: map[string]int{letter: 1}, X: x, Y: y})

		} else if strings.Contains(line, "from") {
			result := re.FindAllString(line, -1)
			x, _ := strconv.Atoi(result[0])
			y, _ := strconv.Atoi(result[1])
			fromLetter := splitSpace[len(splitSpace)-1]

			equations = append(equations, Equation{map[string]int{letter: 1, fromLetter: -1}, x, y})

		} else if strings.Contains(line, "between") {
			bet1Letter := splitSpace[3]
			bet2Letter := splitSpace[5]

			equations = append(equations, Equation{map[string]int{letter: 2, bet1Letter: -1, bet2Letter: -1}, 0, 0})

		} else {
			panic("problem")
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	points, err := SolveLinearSystem(equations)
	if err != nil {
		panic(err)
	}

	result := points["X"]
	fmt.Printf("%d,%d\n", result.X, result.Y)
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
