package y2026

import (
	"aoc-golang/util"
	"slices"
	"strconv"
)

func init() {
	Days[4] = day04
}

func day04(input string) (string, string) {
	barcodes := util.Lines(input)
	instructionCount := 0
	for _, line := range barcodes {
		barcode := []rune(line)
		found, bestProgram := findBarcode(0, barcode, []rune{}, requiredColors(barcode))
		if found {
			// fmt.Println("best program: ", string(bestProgram))
			instructionCount += len(bestProgram)
		} else {
			// fmt.Print("not found for: ", string(barcode))
			// fmt.Println(" | with best of: ", string(bestProgram))
		}
	}
	longBarcode := []rune(input)
	_, bestLong := findBarcode(0, longBarcode, []rune{}, requiredColors(longBarcode))
	return strconv.Itoa(instructionCount), strconv.Itoa(len(bestLong))
}

func isCorrect(program []rune, expected []rune) bool {
	if len(program) < 1 {
		return false
	}
	for i, j := 0, 0; j < len(expected); i, j = (i+1)%len(program), j+1 {
		color := program[i]
		if color != expected[j] && expected[j] != '?' {
			return false
		}
	}
	return true
}

func requiredColors(blurry []rune) []rune {
	required := make([]rune, 0)
	for _, color := range blurry {
		if color == '?' {
			continue
		}
		required = append(required, color)
	}
	if len(required) == 0 {
		required = append(required, 'b')
	}
	return required
}

/*
wez kolejny kolor z barcode i dodaj do programu*
jesli program dziala zwroc
* jesli jest ?, to zawolaj dla wszystkich alternatyw
*/
func findBarcode(index int, expected []rune, program []rune, required []rune) (bool, []rune) {
	if isCorrect(program, expected) {
		return true, program
	}
	if len(program) >= len(expected) {
		return false, []rune{}
	}

	nextExpected := expected[index]
	if nextExpected != '?' {
		program = append(program, nextExpected)
		return findBarcode(index+1, expected, program, required)
	}
	outComes := make([][]rune, 0)
	for _, color := range required {
		altProgram := slices.Clone(program)
		altProgram = append(altProgram, color)
		found, outcome := findBarcode(index+1, expected, altProgram, required)
		if found {
			outComes = append(outComes, outcome)
		}
	}
	found, bestPick := false, make([]rune, 100)
	for _, outcome := range outComes {
		if len(outcome) < len(bestPick) {
			bestPick = outcome
			found = true
		}
	}
	return found, bestPick
}
