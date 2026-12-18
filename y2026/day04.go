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
		found, bestProgram := findBarcode2(barcode, requiredColors(barcode))
		if found {
			// fmt.Println("best program: ", string(bestProgram))
			instructionCount += len(bestProgram)
		} else {
			// fmt.Print("not found for: ", string(barcode))
			// fmt.Println(" | with best of: ", string(bestProgram))
		}
	}
	longBarcode := []rune(input)
	// _, bestLong := findBarcode(0, longBarcode, []rune{}, requiredColors(longBarcode))
	return strconv.Itoa(instructionCount), strconv.Itoa(len(longBarcode))
}

type maybe int

const (
	Maybe maybe = iota
	Yes
	No
)

func checkCorrect(program []rune, expected []rune) maybe {
	if len(program) < 1 {
		return Maybe
	}
	if len(program) > len(expected) {
		return No
	}
	for i, j := 0, 0; j < len(expected); i, j = (i+1)%len(program), j+1 {
		color := program[i]
		if color != expected[j] && expected[j] != '?' {
			// we are inside the cycle, adding a letter will not help
			if i == j {
				return No
			} else {
				return Maybe
			}
		}
	}
	return Yes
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
	switch checkCorrect(program, expected) {
	case Yes:
		return true, program
	case No:
		return false, program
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

/*
mamy sobie liste mozliwych programow
na poczatek sprawdzamy czy ktorys jest ok - jesli tak, to zwroc
jesli jest nie ok - wywal go z listy
do kazdego z maybe ok programow dodaj nastepna potencjalna literke.
* jesli to byl ?, to dodaj tyle programow ile mozliwosci.
*/
func findBarcode2(expected []rune, required []rune) (bool, []rune) {
	programs := make([][]rune, 0)
	programs = append(programs, []rune{})
	return findBarcodeStep(expected, required, programs, 0)
}

func findBarcodeStep(expected []rune, required []rune, programs [][]rune, index int) (bool, []rune) {
	if index >= len(expected) {
		return false, []rune{}
	}
	newPrograms := [][]rune{}

	for _, program := range programs {
		switch checkCorrect(program, expected) {
		case Yes:
			return true, program
		case No:
			continue
		}

		nextExpected := expected[index]
		if nextExpected != '?' {
			program = append(program, nextExpected)
			newPrograms = append(newPrograms, program)
		} else {
			for _, color := range required {
				altProgram := slices.Clone(program)
				altProgram = append(altProgram, color)
				programs = append(programs, altProgram)
			}
		}
	}
	return findBarcodeStep(expected, required, newPrograms, index+1)
}
