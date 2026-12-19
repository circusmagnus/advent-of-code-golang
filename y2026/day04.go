package y2026

import (
	"aoc-golang/util"
	"strconv"
	"strings"
)

func init() {
	Days[4] = day04
}

func day04(input string) (string, string) {
	barcodes := util.Lines(input)
	instructionCount := 0
	for _, line := range barcodes {
		minLength := findBarcodeLength([]rune(line))
		instructionCount += minLength
	}
	longBarcode := []rune(strings.Join(barcodes, ""))
	bestLong := findBarcodeLength(longBarcode)
	return strconv.Itoa(instructionCount), strconv.Itoa(bestLong)
}

func findBarcodeLength(expected []rune) int {
	for length := 1; length <= len(expected); length++ {
		if checkCorrect2(length, expected) {
			return length
		}
	}
	return len(expected)
}

func checkCorrect2(length int, expected []rune) bool {
	for i := range expected {
		for j := i + length; j < len(expected); j += length {
			instruction := expected[i]
			actual := expected[j]
			if instruction != '?' && actual != '?' && instruction != actual {
				return false
			}
		}
	}
	return true
}
