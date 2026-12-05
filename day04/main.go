package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	scanner := bufio.NewScanner(file)

	collors := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	patterns := map[int][][]rune{}

	patterns[1] = make([][]rune, 0)
	for _, c := range collors {
		pat := []rune{
			c,
		}
		patterns[1] = append(patterns[1], pat)
	}

	getPattern := func(l int) [][]rune {
		if l > 50 {
			panic("pattern to long")
		}
		pat, ok := patterns[l]
		if ok {
			return pat
		}
		if !ok {
			// fmt.Printf("Gen pattern of n: %d\n", l)
			prev := patterns[l-1]
			for _, prevPattern := range prev {
				for _, c := range collors {
					newPattern := append(append([]rune{}, prevPattern...), c)

					patterns[l] = append(patterns[l], newPattern)
				}
			}
		}
		return patterns[l]
	}
	processLine := func(line []rune) []rune {
		patternLength := 1
		for {
			patterns := getPattern(patternLength)
			for _, p := range patterns {
				// fmt.Printf("Testing pattern: %s\n", string(p))
				if checkPattern(line, p) {
					return p
				}

			}

			if patternLength > len(line) {
				panic(fmt.Sprintf("no pattern found %s\n", string(line)))
			}
			patternLength++
		}
	}

	intrCount := 0
	longBarCode := []rune{}
	for scanner.Scan() {
		runes := []rune(scanner.Text())
		longBarCode = append(longBarCode, runes...)
		pat := processLine(runes)
		intrCount += len(pat)
	}

	fmt.Printf("day 04, part 01: %d\n", intrCount)
	test := func(cost int) bool {
		for pos := 0; pos < cost; pos++ {
			foundChar := longBarCode[pos]
			for pos2 := pos; pos2 < len(longBarCode); pos2 = pos2 + cost {
				cmpChar := longBarCode[pos2]
				if cmpChar != '?' && foundChar == '?' {
					foundChar = cmpChar
					continue
				}
				conflict := cmpChar != '?' && foundChar != cmpChar
				if conflict {
					return false
				}
			}
		}
		return true
	}
	for i := 1; i <= len(longBarCode); i++ {
		if test(i) {
			fmt.Printf("day 04, part 02: %d\n", i)
			return
		}
	}

}

func checkPattern(line []rune, pattern []rune) bool {
	dbgPattern := "xx"
	isDebugPattern := string(pattern) == dbgPattern
	for i := 0; i < len(line); i++ {
		if line[i] != '?' && line[i] != pattern[i%len(pattern)] {
			if isDebugPattern {
				fmt.Printf(" >> %d.  line: %s, pattern: %s", i, string(line[i]), string(pattern[i%len(pattern)]))
			}
			return false
		}
	}

	return true
}
