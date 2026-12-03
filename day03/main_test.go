package main

import "testing"

func TestSingleSquaresPart1(t *testing.T) {
	gridStrings := []string{
		"#...#\n.....\n.....\n.....\n#...#",
		".#..#\n.....\n.....\n.#..#\n.....",
		".....\n.....\n.##..\n.##..\n.....",
		"#.###\n.##.#\n##.##\n.#.#.\n.##.#",
	}

	for _, gridString := range gridStrings {
		grid := parseInput(gridString)
		result := Part1(grid)
		if result != 1 {
			t.Errorf("Grid:\n%s\nExpected 1, got %d", gridString, result)
		}
	}

}

func TestDoubleSquarePart1(t *testing.T) {
	gridStrings := []string{
		"#..#\n.##.\n.##.\n#..#",
		"#...#\n.....\n..#.#\n.....\n#.#.#",
		"#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#",
		".##..\n.##.#\n.....\n#.##.\n..##.",
	}

	for _, gridString := range gridStrings {
		grid := parseInput(gridString)
		result := Part1(grid)
		if result != 2 {
			t.Errorf("Grid:\n%s\nExpected 2, got %d", gridString, result)
		}
	}
}

func TestOtherSquarePart1(t *testing.T) {
	gridString1 := "#.#.#\n.....\n#.#.#\n.....\n#.#.#"
	grid := parseInput(gridString1)
	result := Part1(grid)
	if result != 5 {
		t.Errorf("Grid:\n%s\nExpected 5, got %d", gridString1, result)
	}

	gridString2 := "#####\n#####\n#####\n#####\n#####"
	grid = parseInput(gridString2)
	result = Part1(grid)
	if result != 30 {
		t.Errorf("Grid:\n%s\nExpected 30, got %d", gridString2, result)
	}
}