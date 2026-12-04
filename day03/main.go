package main

import (
	"fmt"
	"os"
)

func main() {
	max_file := 100000
	file, _ := os.Open("input.txt")
	buff := make([]byte, max_file)

	n, _ := file.Read(buff)

	if n == max_file {
		panic("bigger file here")
	}

	// chain := []string{"r", "o", "y", "g", "b", "v", "r", "o", "y", "g", "b", "v"}

	// program := make([]string, n, n)
	trees := map[int]map[int]bool{}
	rows := 0
	cols := 0
	col := 0
	for x := 0; x < n; x++ {
		if _, ok := trees[rows]; !ok {
			trees[rows] = map[int]bool{}
		}

		ch := buff[x]
		if ch == '#' {
			trees[rows][col] = true
		}

		col++
		if ch == '\n' {
			rows++
			col = 0
			if rows == 1 {
				cols = x
			}
		}
	}
	rows++

	maxSpan := rows
	if cols > maxSpan {
		maxSpan = cols
	}
	squareCount := 0
	rotSquareCount := 0
	// fmt.Printf("%v", trees)
	for span := maxSpan; span > 0; span-- {
		// fmt.Printf("Span : %d\n", span)
		for y := 0; y < rows; y++ {
			for x := 0; x < cols; x++ {
				if isSquare(trees,
					x, y,
					x, y+span,
					x+span, y,
					x+span, y+span,
				) {
					squareCount++
				}
				if span < maxSpan {

					for sd := 1; sd < span; sd++ {
						d1 := sd
						d2 := span - sd

						// fmt.Printf("\n\nTranslation %d %d\n", d1, d2)

						tlx := x
						tly := y

						trx := tlx + d2
						try := tly + d1

						brx := trx - d1
						bry := try + d2

						blx := brx - d2
						bly := bry - d1
						if isSquare(trees,
							tlx, tly,
							trx, try,
							brx, bry,
							blx, bly,
						) {
							// fmt.Printf("YES")
							rotSquareCount++
						}
					}
				}

			}
		}
	}

	fmt.Printf("Squares : %d\n", squareCount)
	fmt.Printf("Rot Squares : %d\n", rotSquareCount+squareCount)
}

func isSquare(trees map[int]map[int]bool, x1, y1, x2, y2, x3, y3, x4, y4 int) bool {
	_, tl := trees[y1][x1]
	_, tr := trees[y2][x2]
	_, bl := trees[y3][x3]
	_, br := trees[y4][x4]
	// fmt.Printf("Test: (%d, %d) (%d, %d) (%d, %d) (%d, %d) \n", y1, x1, y2, x2, y3, x3, y4, x4)
	return tl && tr && bl && br
}
