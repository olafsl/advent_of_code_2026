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

	instructions, err := input.ReadText(path)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Part 1:", Part1(instructions))
	fmt.Println("Part 2:", Part2(instructions))
}



func Part1(instructions string) int {

	Colours := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	current := 0
	steps := 0

	for _, instruction := range instructions {
		// fmt.Println(instruction, Colours[instruction])
		step := ((Colours[instruction] + 6) - current) % 6
		if step == 0 {
			step = 6
		}
		// fmt.Println(Colours[instruction], current, step)

		steps += step
		current = (current + step) % 6

	}

	return steps

}

func Part2(instructions string) int {
	fmt.Println("Instructions:", instructions)

	Colours := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	Numbers := map[int]int{0: 0, 5: 0, 4: 0, 3: 0, 2: 0, 1: 0}

	for _, instruction := range instructions {
		Numbers[Colours[instruction]]++
	}

	fmt.Println("Numbers:", Numbers)
	Thing := [6]int{Numbers[0], Numbers[5], Numbers[4], Numbers[3], Numbers[2], Numbers[1]}

	fmt.Println("Thing:", Thing)
	steps := 0
	step := 0

	for i, count := range Thing {
		fmt.Println("Colour index:", i)
		fmt.Println("Count:", count)
		fmt.Println("Steps so far:", steps)
		if count == 0 {
			continue
		}
		if count == 1 {
			steps += (step + 6) - i
			step = i
		}
		if count > 1 {
			steps += (step + 6) - i
			steps += 6 * (count - 1)
			step = i
		}
		fmt.Println("Steps so far:", steps)

	}

	fmt.Println("Total steps:", steps)

	return steps

}
