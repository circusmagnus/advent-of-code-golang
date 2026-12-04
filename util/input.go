package util

import (
	"os"
	"strconv"
	"strings"
)

// ReadInput reads a puzzle input file and trims trailing newlines.
func ReadInput(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}

// Lines splits an input string into lines, normalizing CRLF to LF.
func Lines(s string) []string {
	if s == "" {
		return nil
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n")
}

// Ints parses each non-empty line into an integer.
func Ints(s string) ([]int, error) {
	lines := Lines(s)
	nums := make([]int, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			return nil, err
		}
		nums = append(nums, n)
	}
	return nums, nil
}
