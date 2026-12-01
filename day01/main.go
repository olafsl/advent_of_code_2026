package main

import (
	"fmt"
	"log"
	"os"

	"advent_of_code_2026/input"
)

func main() {
	path := "day01/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	lines, err := input.ReadLines(path)
	if err != nil {
		log.Fatal(err)
	}
	// nums, err := input.StringsToInts(lines)
	// if err != nil {
	//	log.Fatal(err)
	//}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(nums []string) int {
	ids := make(map[string]int)

	for _, id := range(nums) {
		fmt.Println("Id: ", id)
		ids[id] += 1
		fmt.Println("Ids: ", ids)
	}

	return 9
}

func part2(nums []string) int {
	return 0
}
