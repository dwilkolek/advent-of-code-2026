package main

import (
	"fmt"
	"os"
)

func main() {
	file, _ := os.Open("input.txt")
	buff := make([]byte, 10000)

	n, _ := file.Read(buff)
	fmt.Printf("%d ", n)
	// chain := []string{"r", "o", "y", "g", "b", "v", "r", "o", "y", "g", "b", "v"}

	program := make([]string, n, n)
	for i := 0; i < n; i++ {
		program[i] = string(buff[i])
	}
	distance := travel(program)
	fmt.Printf("day 02, part 1 = %d\n", distance)

	new_program := rearrange(program)
	distance = travel(new_program)
	fmt.Printf("day 02, part 2 = %d\n", distance)

}

func rearrange(program []string) []string {
	new_program := make([]string, len(program))
	counters := map[string]int{}

	for _, ch := range program {
		counter, ok := counters[ch]
		if !ok {
			counters[ch] = 1
		} else {
			counters[ch] = counter + 1
		}
	}

	orders := []string{"r", "v", "b", "g", "y", "o"}
	glob_prog_counter := 0
	for _, o := range orders {
		count, ok := counters[o]
		if ok {
			for i := 0; i < count; i++ {
				new_program[glob_prog_counter] = o
				glob_prog_counter++
			}
		}
	}

	return new_program
}

func travel(program []string) int {
	chain := map[string]int{
		"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5,
	}

	distance := 0
	atCh := "r"
	for _, targetCh := range program {
		// fmt.Printf("%s ", string(buff[i]))
		// targetCh := string(buff[i])
		from := chain[atCh]
		to := chain[targetCh]

		diff := to - from
		if diff == 0 {
			diff = 6
		}
		if diff < 0 {
			diff = 6 + to - from
		}

		distance += diff

		fmt.Printf("From %s[%d] to %s[%d] -> %d\n", atCh, from, targetCh, to, diff)
		atCh = targetCh
	}

	return distance

}
