package main

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
	"time"

	"advent_of_code_2026/input"
)

func main() {
	buttonString, err := input.ReadText()
	if err != nil {
		log.Fatal(err)
	}
	buttonStrings := strings.Split(buttonString, " ")
	buttons := ParseButtons(buttonStrings)

	timeStart := time.Now()
	fmt.Println("Part 1:", Part1(buttons))
	fmt.Println("Part 1 took:", time.Since(timeStart))
	timeStart = time.Now()
	fmt.Println("Part 2:", Part2(buttons))
	fmt.Println("Part 2 took:", time.Since(timeStart))
}

func ParseButton(buttonString string) func(input int) int {
	command := buttonString[1 : len(buttonString)-1]
	switch {
	case command == "oct":
		return func(input int) int {
			result, _ := strconv.Atoi(fmt.Sprintf("%o", input))
			return result
		}
	case command == "bksp":
		return func(input int) int { return input / 10 }
	case command[0] == '*':
		return func(input int) int { return input * int(command[1]-'0') }
	case command[0] == '/':
		return func(input int) int { return input / int(command[1]-'0') }
	case len(command) == 4:
		return func(input int) int {
			string_rep := strconv.Itoa(input)
			new_string := strings.ReplaceAll(string_rep, string(command[0]), string(command[3]))
			result, _ := strconv.Atoi(new_string)
			return result
		}
	default:
		return func(input int) int { return input*10 + int(command[0]-'0') }
	}
}

func ParseButtons(buttonStrings []string) []func(input int) int {
	buttons := []func(int) int{}
	for _, buttonString := range buttonStrings {
		buttons = append(buttons, ParseButton(buttonString))
	}
	return buttons
}

func PressAnyButton(display int, buttons []func(int) int) []int {
	result := []int{}
	for _, button := range buttons {
		result = append(result, button(display))
	}
	return result
}

func Part1(buttons []func(int) int) int {
	results := []int{0}

	old_results := []int{0}
	sum := 0
	for i := 1; i <= 3; i++ {
		new_results := []int{}

		for _, result := range old_results {
			for _, new_result := range PressAnyButton(result, buttons) {
				if !slices.Contains(results, new_result) {
					results = append(results, new_result)
					new_results = append(new_results, new_result)
					sum += new_result
				}
			}
		}

		old_results = []int{}
		for _, item := range new_results {
			old_results = append(old_results, item)
		}
	}

	return sum
}

func Part2(buttons []func(int) int) int {
	results := []int{0}
	old_results := []int{0}
	sum := 0

	for len(old_results) != 0 {
		new_results := []int{}

		for _, result := range old_results {
			for _, new_result := range PressAnyButton(result, buttons) {
				if !slices.Contains(results, new_result) && new_result <= 9999 {
					results = append(results, new_result)
					new_results = append(new_results, new_result)
					sum += new_result
				}
			}
		}

		old_results = []int{}
		for _, item := range new_results {
			old_results = append(old_results, item)
		}
	}

	return sum
}
