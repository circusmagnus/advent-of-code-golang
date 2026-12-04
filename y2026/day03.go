package y2026

import (
	"aoc-golang/util"
	"strconv"
)

func init() {
	Days[3] = day03
}

type Matrix [][]rune
type Position = util.Position

func day03(input string) (string, string) {
	lines := util.Lines(input)
	matrix := make([][]rune, len(lines))
	for i, line := range lines {
		matrix[i] = []rune(line)
	}
	squares := countSquares(matrix)
	return strconv.Itoa(squares), ""
}

func countSquares(matrix Matrix) int {
	totalCount := 0
	for y, row := range matrix {
		for x, thing := range row {
			if thing == '#' {
				squares := countSquaresAtPos(matrix, Position{X: x, Y: y})
				totalCount += squares
			}
		}
	}
	return totalCount
}

func countSquaresAtPos(matrix Matrix, position Position) int {
	squareCount := 0
	for offset := 1; offset+position.X < len(matrix) && offset+position.Y < len(matrix); offset++ {
		topRight := Position{X: position.X + offset, Y: position.Y}
		bottomLeft := Position{X: position.X, Y: position.Y + offset}
		bottomRight := Position{X: position.X + offset, Y: position.Y + offset}

		if matrix.hasTree(topRight) && matrix.hasTree(bottomLeft) && matrix.hasTree(bottomRight) {
			squareCount++
		}
	}
	return squareCount
}

func (m Matrix) hasTree(position Position) bool {
	return m[position.Y][position.X] == '#'
}
