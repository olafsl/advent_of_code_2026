package main

import (
	"fmt"
	"log"
	"os"

	"advent_of_code_2026/input"
)

func main() {
	path := "template/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	lines, err := input.ReadLines(path)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", part1(lines))
	fmt.Println("Part 2:", part2(lines))
}

func part1(lines []string) int {
	return len(lines)
}

func part2(lines []string) int {
	return 0
}
