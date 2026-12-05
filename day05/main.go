package main

import (
	"fmt"
	"maps"
	"strconv"
	"strings"
)

type RegOp func(int) int

var fucks = map[string]RegOp{}

func main() {
	input := `[9] [*9] [/2] [1->9] [oct] [bksp]`

	buttons := strings.Split(input, "] [")
	for i, btn := range buttons {
		buttons[i] = strings.Replace(strings.Replace(btn, "[", "", -1), "]", "", -1)
	}

	for _, button := range buttons {
		ch := button[0]
		switch ch {
		case '*':
			num, err := strconv.Atoi(button[1:])
			if err != nil {
				panic(err)
			}
			fucks[button] = func(reg int) int {
				return reg * num
			}
		case '/':
			num, err := strconv.Atoi(button[1:])
			if err != nil {
				panic(err)
			}
			fucks[button] = func(reg int) int {
				return reg / num
			}

		case 'o':
			fucks[button] = func(reg int) int {
				n, err := strconv.Atoi(fmt.Sprintf("%o", reg))
				if err != nil {
					panic(err)
				}
				return n
			}
		case 'b':
			fucks[button] = func(reg int) int {
				if reg < 10 {
					return 0
				}

				return reg / 10
			}
		default:

			if strings.Contains(button, "->") {
				numsS := strings.Split(button, "->")
				fucks[button] = func(reg int) int {
					n, err := strconv.Atoi(strings.Replace(fmt.Sprintf("%d", reg), numsS[0], numsS[1], -1))
					if err != nil {
						panic(err)
					}
					return n
				}
			} else {
				n, err := strconv.Atoi(button)
				if err != nil {
					panic(err)
				}
				fucks[button] = func(reg int) int {
					if reg == 0 {
						return n
					}
					n, _ := strconv.Atoi(fmt.Sprintf("%d%s", reg, button))
					return n
				}
			}
		}

	}

	part01()
	part02()

}

func part01() {
	results := map[string]int{"": 0}
	for len := 1; len <= 3; len++ {
		newResults := map[string]int{}
		for code, res := range results {
			for newOp, fn := range fucks {
				newCode := code + "[" + newOp + "]"
				if _, ok := newResults[newCode]; !ok {
					newResults[newCode] = fn(res)
				}
			}
		}
		merged := make(map[string]int)
		maps.Copy(merged, results)
		maps.Copy(merged, newResults)
		results = merged
	}

	sum := 0

	uniqueNums := map[int]bool{}
	for _, res := range results {
		ok := uniqueNums[res]
		if !ok {
			uniqueNums[res] = true
			sum += res
		}

	}

	fmt.Printf("day 05, part 01: %d\n", sum)
}

func part02() {
	maps := take(0, map[int]bool{0: true})
	sum := 0
	for res := range maps {
		sum += res
	}

	fmt.Printf("day 05, part 02: %d\n", sum)
}

func take(reg int, known map[int]bool) map[int]bool {
	newMap := known
	for _, fn := range fucks {
		newV := fn(reg)
		_, ok := known[newV]
		if !ok && newV < 10000 {
			known[newV] = true
			newMap = take(newV, newMap)
		}
	}
	return newMap
}
