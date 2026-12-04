package main

import "testing"

// func TestSingleSquaresPart1(t *testing.T) {
// 	gridStrings := []string{
// 		"#...#\n.....\n.....\n.....\n#...#",
// 		".#..#\n.....\n.....\n.#..#\n.....",
// 		".....\n.....\n.##..\n.##..\n.....",
// 		"#.###\n.##.#\n##.##\n.#.#.\n.##.#",
// 	}

// 	for _, gridString := range gridStrings {
// 		grid := parseInput(gridString)
// 		result := Part1(grid)
// 		if result != 1 {
// 			t.Errorf("Grid:\n%s\nExpected 1, got %d", gridString, result)
// 		}
// 	}

// }

// func TestDoubleSquarePart1(t *testing.T) {
// 	gridStrings := []string{
// 		"#..#\n.##.\n.##.\n#..#",
// 		"#...#\n.....\n..#.#\n.....\n#.#.#",
// 		"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
// 		".##..\n.##.#\n.....\n#.##.\n..##.",
// 	}

// 	for _, gridString := range gridStrings {
// 		grid := parseInput(gridString)
// 		result := Part1(grid)
// 		if result != 2 {
// 			t.Errorf("Grid:\n%s\nExpected 2, got %d", gridString, result)
// 		}
// 	}
// }

// func TestOtherSquarePart1(t *testing.T) {
// 	gridString1 := "#.#.#\n.....\n#.#.#\n.....\n#.#.#"
// 	grid := parseInput(gridString1)
// 	result := Part1(grid)
// 	if result != 5 {
// 		t.Errorf("Grid:\n%s\nExpected 5, got %d", gridString1, result)
// 	}

// 	gridString2 := "#####\n#####\n#####\n#####\n#####"
// 	grid = parseInput(gridString2)
// 	result = Part1(grid)
// 	if result != 30 {
// 		t.Errorf("Grid:\n%s\nExpected 30, got %d", gridString2, result)
// 	}
// }

func TestSingleSquaresPart2(t *testing.T) {
	gridStrings := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#..#\n.....\n.....\n.#..#\n.....",
		"..#..\n.....\n#...#\n.....\n..#..",
		"....#..\n.......\n#......\n.......\n......#\n.......\n..#....",
	}

	for _, gridString := range gridStrings {
		grid := parseInput(gridString)
		result := Part2(grid)
		if result != 1 {
			t.Errorf("Grid:\n%s\nExpected 1, got %d", gridString, result)
		}
	}
}

func Test6SquaresPart2(t *testing.T) {
	gridStrings := []string{
		"#..#..#\n.......\n.......\n#..#..#\n.......\n.......\n#..#..#",
		"..#....\n....#..\n.#....#\n...#...\n#....#.\n..#....\n....#..",
	}

	for _, gridString := range gridStrings {
		grid := parseInput(gridString)
		result := Part2(grid)
		if result != 6 {
			t.Errorf("Grid:\n%s\nExpected 6, got %d", gridString, result)
		}
	}
}

func Test5SquarePart2(t *testing.T) {
	gridStrings := "#.###\n.##.#\n##.##\n.#.#.\n.##.#"

	grid := parseInput(gridStrings)
	result := Part2(grid)
	if result != 5 {
		t.Errorf("Grid:\n%s\nExpected 5, got %d", gridStrings, result)
	}
}

func TestManySquaresPart2(t *testing.T) {
	gridString := "#######\n#######\n#######\n#######\n#######\n#######\n#######"
	grid := parseInput(gridString)
	result := Part2(grid)
	if result != 196 {
		t.Errorf("Grid:\n%s\nExpected 196, got %d", gridString, result)
	}
}
