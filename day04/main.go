package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"advent_of_code_2026/input"
)

func main() {
	path := "template/input.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	barcodes, err := input.ReadLines(path)
	if err != nil {
		log.Fatal(err)
	}

	barcode, err := input.ReadText(path)
	if err != nil {
		log.Fatal(err)
	}
	barcode = strings.Replace(barcode, "\n", "", -1)

	timeStart := time.Now()
	fmt.Println("Part 1:", Part1(barcodes))
	fmt.Println("Part 1 took:", time.Since(timeStart))
	timeStart = time.Now()
	fmt.Println("Part 2:", InstructionsRequired(barcode))
	fmt.Println("Part 2 took:", time.Since(timeStart))
}

func Part1(barcodes []string) int {
	sum := 0
	for _, barcode := range barcodes {
		fmt.Println(barcode)
		sum += InstructionsRequired(barcode)
	}

	return sum
}

func InstructionsRequired(barcode string) int {
	for instructionLength := 1; instructionLength <= len(barcode); instructionLength++ {
		if IsInstructionLengthValid(barcode, instructionLength) {
			return instructionLength
		}
	}
	return 0
}

func IsInstructionLengthValid(barcode string, instructionLength int) bool {
	letters := strings.Split(barcode, "")
	set := make([]string, instructionLength)
	for i, letter := range letters {
		switch {
		case letter == "?":
			continue
		case set[i%instructionLength] != "" && set[i%instructionLength] != letter:
			return false
		default:
			set[i%instructionLength] = letter

		}
	}
	for i, letter := range set {
		if letter == "" {
			set[i] = "?"
		}
	}
	return true
}
