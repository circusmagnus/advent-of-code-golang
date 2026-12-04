package y2018

import (
	"aoc-golang/util"
	"strconv"
)

func init() {
	Days[2] = day02
}

func day02(input string) (string, string) {
	ids := util.Lines(input)
	tupleCount := 0
	tripleCount := 0
	symbolCounts := make(map[rune]int)
	for _, line := range ids {
		// fmt.Println("line: ", line)
		for _, letter := range line {
			symbolCounts[letter] += 1
		}
		// fmt.Println("map: ", symbolCounts)

		tuple, triple := false, false
		for _, count := range symbolCounts {
			switch {
			case count == 2 && !tuple:
				tupleCount += 1
				tuple = true
			case count == 3 && !triple:
				tripleCount += 1
				triple = true
			}
		}
		clear(symbolCounts)
	}
	// fmt.Println("tupleCount: ", tupleCount, "tripleCount: ", tripleCount)
	result := tupleCount * tripleCount
	return strconv.Itoa(result), similar(ids)
}

func similar(ids []string) string {
	for i := 0; i < len(ids)-1; i++ {
		first := ids[i]
		for j := i + 1; j < len(ids); j++ {
			second := ids[j]
			if ok, found := compare(first, second); ok {
				return found
			}
		}
	}
	return "error"
}

func compare(first, second string) (bool, string) {
	diff := 0
	diffIndex := -1
	for i := 0; i < len(first); i++ {
		if first[i] != second[i] {
			diff++
			diffIndex = i
		}
		if diff > 1 {
			return false, ""
		}
	}
	if diff < 1 {
		return false, ""
	}
	found := first[:diffIndex] + first[diffIndex+1:]
	return true, found
}
