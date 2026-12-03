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

	fmt.Println("Part 1:", Part1(lines))
	fmt.Println("Part 2:", Part2(lines))
}

func PrepareInput(lines []string) map[int]int {
	nums, err := input.StringsToInts(lines)
	if err != nil {
		log.Fatal(err)
	}

	ids := make(map[int]int)
	for _, id := range(nums) {
		ids[id] += 1
	}
	return ids
}

func Part1(lines []string) int {
	ids := PrepareInput(lines)

	highId1 := [2]int{0, 0}
	highId2 := [2]int{0, 0}
	highId3 := [2]int{0, 0}

	for i, amount := range ids {
		switch {
		case amount > highId1[1]:
			highId3 = highId2
			highId2 = highId1
			highId1 = [2]int{i, amount}
		case amount > highId2[1]:
			highId3 = highId2
			highId2 = [2]int{i, amount}
		case amount > highId3[1]:
			highId3 = [2]int{i, amount}
		}
	}

	return highId1[0] * highId2[0] * highId3[0]
}

func Part2(lines []string) int {
	ids := PrepareInput(lines)

	highId1 := [2]int{0, 0}
	highId2 := [2]int{0, 0}
	highId3 := [2]int{0, 0}

	for i, amount := range ids {
		switch {
		case amount < highId1[1] || highId1[1] == 0:
			highId3 = highId2
			highId2 = highId1
			highId1 = [2]int{i, amount}
		case amount < highId2[1] || highId2[1] == 0:
			highId3 = highId2
			highId2 = [2]int{i, amount}
		case amount < highId3[1] || highId3[1] == 0:
			highId3 = [2]int{i, amount}
		}
	}

	fmt.Println("High IDs:", highId1, highId2, highId3)

	return highId1[0] * highId2[0] * highId3[0]
}
