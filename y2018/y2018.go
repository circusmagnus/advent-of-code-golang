package y2018

import "fmt"

// Solver computes Part 1 and Part 2 answers from the raw puzzle input.
type Solver func(input string) (string, string)

// Days maps a day number (1-25) to its Solver.
var Days = map[int]Solver{}

// Run executes the solver for the given day and prints both parts.
func Run(day int, input string) error {
	solve, ok := Days[day]
	if !ok {
		return fmt.Errorf("2018 day %d not implemented", day)
	}
	p1, p2 := solve(input)
	fmt.Printf("Part 1: %s\nPart 2: %s\n", p1, p2)
	return nil
}
