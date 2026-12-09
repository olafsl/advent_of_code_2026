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
	input, err := input.ReadLines()
	if err != nil {
		log.Fatal(err)
	}

	timeStart := time.Now()
	fmt.Println("Part 1:", PartA(input))
	fmt.Println("Part 1 took:", time.Since(timeStart))
	timeStart = time.Now()
	fmt.Println("Part 2:", PartB(input))
	fmt.Println("Part 2 took:", time.Since(timeStart))
}

func PartA(input []string) string {
	passphrase := strings.Replace(input[0], "Seed: ", "", 1)
	start, _ := strconv.Atoi(strings.Replace(input[1], "Password start: ", "", 1))
	length, _ := strconv.Atoi(strings.Replace(input[2], "Password length: ", "", 1))

	for i := 1; len(passphrase) < start+length; i++ {
		chunk := strings.Clone(passphrase[i-1 : i*2-1])
		for i := 1; i <= len(chunk); i++ {
			passphrase += fmt.Sprintf("%c", chunk[len(chunk)-i])
		}
		// fmt.Println("Passphrase:", passphrase, "chunk:", chunk)
	}

	fmt.Println("Final passphrase:", passphrase)
	fmt.Println("Returning passphrase segment:", passphrase[start-1:start+length-1])
	return passphrase[start-1 : start+length-1]
}

func PartB(input []string) string {
	passphrase := strings.Replace(input[0], "Seed: ", "", 1)
	start, _ := strconv.Atoi(strings.Replace(input[1], "Password start: ", "", 1))
	length, _ := strconv.Atoi(strings.Replace(input[2], "Password length: ", "", 1))

	mapping := map[rune][]int{}
	for index, letter := range passphrase {
		mapping[letter] = slices.Grow(mapping[letter], 100000000)
		mapping[letter] = append(mapping[letter], index)
	}

	fmt.Println(mapping)
	start += 100000000000000

	sum_i := len(passphrase)
	start_timer := time.Now()
	for i := 1; sum_i < start+length; i++ {
		fmt.Printf("\rIteration %d sum_i: %d time elapsed: %s\r", i, sum_i, time.Since(start_timer))

		for j := i - 1; j < i*2-1; j++ {
			sum_i++

			for letter, indices := range mapping {
				// fmt.Println("Mapping:", mapping)
				// fmt.Println("Checking letter", letter, "at index", j)
				if slices.Contains(indices, j) {
					// fmt.Println("Letter", letter, "found at index", j, "adding new index", sum_i-1)
					mapping[letter] = slices.Insert(mapping[letter], 0, sum_i-1)
					// fmt.Println(mapping)
					break
				}
			}
		}
		for letter, indices := range mapping {
			mapping[letter] = slices.DeleteFunc(indices, func(k int) bool {
				return k > sum_i
			})
		}
		// fmt.Println("Iteration", i, " mapping size:", mapping)

	}
	fmt.Println("Part B loop took:", time.Since(start_timer))

	pass := ""
	for i := start - 1; i < start+length-1; i++ {
		for letter, indices := range mapping {
			if slices.Contains(indices, i) {
				pass += string(letter)
				break
			}
		}
	}
	fmt.Println("Returning passphrase segment:", pass)

	return pass
}
