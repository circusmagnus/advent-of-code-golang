package y2026

import (
	"aoc-golang/util"
	"strconv"
)

func init() {
	Days[1] = day01
}

func day01(input string) (string, string) {
	ids, err := util.Ints(input)
	if err != nil {
		return "cannot read int input", ""
	}
	idCounts := make(map[int]int)
	for _, id := range ids {
		idCounts[id] += 1
	}
	looseSorted := make([][]int, 100_000)

	for key, value := range idCounts {
		looseSorted[value] = append(looseSorted[value], key)
	}

	results := make([]int, 0)
	for i := len(looseSorted) - 1; i > -1 && len(results) < 3; i-- {
		results = append(results, looseSorted[i]...)
	}
	results = results[:3:3]
	result := results[0] * results[1] * results[2]

	results2 := make([]int, 0)
	for i := 0; i < len(looseSorted) && len(results2) < 3; i++ {
		results2 = append(results2, looseSorted[i]...)
	}
	results2 = results2[:3:3]
	result2 := results2[0] * results2[1] * results2[2]
	return strconv.Itoa(result), strconv.Itoa(result2)
}
