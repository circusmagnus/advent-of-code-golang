package y2026

import (
	"aoc-golang/util"
	"strconv"
)

func init() {
	Days[2] = day02
}

func day02(input string) (string, string) {
	program := []rune(util.Lines(input)[0])
	pattern := []rune{'r', 'o', 'y', 'g', 'b', 'v'}

	totalDist := countDist(program, pattern)
	rearranged := rearrange(program, pattern)
	distance2 := countDist(rearranged, pattern)

	return strconv.Itoa(totalDist), strconv.Itoa(distance2)
}

func countDist(program, pattern []rune) int {
	totalDist := 0
	for i := 0; i < len(program); i++ {
		a := 'r'
		if i > 0 {
			a = program[i-1]
		}
		b := program[i]
		totalDist += dist(a, b, pattern)
	}
	return totalDist
}

func rearrange(program []rune, pattern []rune) []rune {
	result := make([]rune, 0, len(program))
	programMap := make(map[rune]int)
	for _, val := range program {
		programMap[val] += 1
	}
	rCount := programMap['r']
	for i := 0; i < rCount; i++ {
		result = append(result, 'r')
	}

	for i := len(pattern) - 1; i > 0; i-- {
		letter := pattern[i]
		count := programMap[letter]
		for j := 0; j < count; j++ {
			result = append(result, letter)
		}
	}
	// fmt.Println("rearranged: ", string(result))
	return result
}

func dist(a, b rune, pattern []rune) int {
	var aIndex, bIndex int
	for index, val := range pattern {
		if val == a {
			aIndex = index
		}
		if val == b {
			bIndex = index
		}
	}
	dist := len(pattern)
	if bIndex > aIndex {
		dist = bIndex - aIndex
	} else if bIndex < aIndex {
		dist = (len(pattern) - aIndex) + bIndex
	}
	return dist
}
