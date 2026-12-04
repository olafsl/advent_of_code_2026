package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"advent_of_code_2026/input"
)

func main() {
	gridString, err := input.ReadText()
	if err != nil {
		log.Fatal(err)
	}
	grid := parseInput(gridString)

	timeStart := time.Now()
	fmt.Println("Part 1:", Part1(grid))
	fmt.Println("Part 1 took:", time.Since(timeStart))
	timeStart = time.Now()
	fmt.Println("Part 2:", Part2(grid))
	fmt.Println("Part 2 took:", time.Since(timeStart))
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
			if cell {
				for k := 1; i+k < len(grid) && j+k < len(row); k++ {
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
	squares := 0
	for i, row := range grid {
		for j, cell := range row {
			if cell {
				for k := 1; j-k >= 0; k++ {
					for l := 0; i+l+k < len(grid) && j+l < len(row); l++ {
						if grid[i+k][j+l] && grid[i+l][j-k] && grid[i+l+k][j+l-k] {
							squares++
						}
					}
				}
			}
		}
	}
	return squares
}
