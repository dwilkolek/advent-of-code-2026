package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, _ := os.Open("input.txt")
	scanner := bufio.NewScanner(file)

	var mapIntCount map[int]int = map[int]int{}

	for scanner.Scan() {
		line := scanner.Text() // GET the line string
		id, _ := strconv.Atoi(line)
		count, ok := mapIntCount[id]
		if !ok {
			mapIntCount[id] = 1
		} else {
			mapIntCount[id] = count + 1
		}
	}
	keyCount := len(mapIntCount)
	sortedIds := make([]int, 0, keyCount)
	for key := range mapIntCount {
		sortedIds = append(sortedIds, key)
	}

	sort.Slice(sortedIds, func(i, j int) bool { return mapIntCount[sortedIds[i]] > mapIntCount[sortedIds[j]] })

	fmt.Printf("part 1: %d\n", sortedIds[0]*sortedIds[1]*sortedIds[2])

	fmt.Printf("part 2: %d\n", sortedIds[keyCount-1]*sortedIds[keyCount-2]*sortedIds[keyCount-3])

}
