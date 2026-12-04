package main

import (
	"fmt"
	"os"
	"strconv"

	"aoc-golang/util"
	"aoc-golang/y2018"
	"aoc-golang/y2026"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: go run . <year> <day>")
		os.Exit(1)
	}

	year, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid year %q: %v\n", os.Args[1], err)
		os.Exit(1)
	}

	day, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "invalid day %q: %v\n", os.Args[2], err)
		os.Exit(1)
	}

	inputPath := fmt.Sprintf("data-%d/day%d.txt", year, day)
	input, err := util.ReadInput(inputPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error reading %s: %v\n", inputPath, err)
		os.Exit(1)
	}

	switch year {
	case 2018:
		if err := y2018.Run(day, input); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case 2026:
		if err := y2026.Run(day, input); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "year %d not implemented\n", year)
		os.Exit(1)
	}
}
