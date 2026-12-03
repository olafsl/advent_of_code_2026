package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"advent_of_code_2026/input"
)

func main() {
	path := "template/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	gridString, err := input.ReadText(path)
	if err != nil {
		log.Fatal(err)
	}
	grid := parseInput(gridString)

	fmt.Println("Part 1:", Part1(grid))
	fmt.Println("Part 2:", Part2(grid))
}


func parseInput(gridString string) [][]bool {
	grid := [][]bool{}
	for _, line := range strings.Split(gridString, "\n") {
		row := []bool{}
		for _, char := range line {
			if char == '#' {
				row = append(row, true)
			} else {
				row = append(row, false)
			}
		}
		grid = append(grid, row)
	}
	return grid
}


func Part1(grid [][]bool) int {
	squares := 0
	for i, row := range grid {
		for j, cell := range row {
			fmt.Printf("Checking cell (%d, %d)\n", i, j)
			if cell {
				fmt.Printf("Found filled cell at (%d, %d)\n", i, j)
				for k:=1; i+k < len(grid) && j+k < len(row); k++ {
					fmt.Printf("Checking potential square with top-left at (%d, %d) and size %d\n", i, j, k)
					if grid[i+k][j] && grid[i][j+k] && grid[i+k][j+k] {
						squares++
					}
				}
			}
		}
	}
	return squares
}


func Part2(grid [][]bool) int {

	return 0
}