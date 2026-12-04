package y2018

import (
	"aoc-golang/util"
	"strconv"
)

func init() {
	Days[1] = day01
}

func day01(input string) (string, string) {
	freqChanges, err := util.Ints(input)
	currFreq := 0
	if err != nil {
		println("cannot parse ints")
		return "", ""
	}

	for _, change := range freqChanges {
		currFreq = currFreq + change
	}

	return strconv.Itoa(currFreq), strconv.Itoa(findDouble(freqChanges))
}

func findDouble(changes []int) int {
	frqMap := make(map[int]struct{})
	currFreq := 0
	frqMap[currFreq] = util.Empty
	index := 0
	doubleFrq := 0
	for seeking := true; seeking; index = (index + 1) % len(changes) {
		change := changes[index]
		// fmt.Println("change: ", change)
		currFreq += change
		// fmt.Println("currFrq: ", currFreq)
		if _, ok := frqMap[currFreq]; ok {
			doubleFrq = currFreq
			seeking = false
		}
		frqMap[currFreq] = util.Empty
	}
	return doubleFrq
}
