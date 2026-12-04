package input

import (
	"bufio"
	"os"
	"strconv"
)

// ReadLines reads a text file and returns its lines as a slice of strings.
func ReadLines() ([]string, error) {
	path := "./input.txt"
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	// Raise the max line size from 64KB to 1MB for puzzles with very long single-line inputs.
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

// ReadText reads an entire text file and returns its contents as a single string.
func ReadText() (string, error) {
	path := "./input.txt"
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

func StringsToInts(strings []string) ([]int, error) {
	ints := make([]int, len(strings))
	for i, s := range strings {
		n, err := strconv.Atoi(s)
		if err != nil {
			return nil, err
		}
		ints[i] = n
	}
	return ints, nil
}
