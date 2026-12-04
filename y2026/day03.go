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
	rotated := countRotatedSquares(matrix)
	return strconv.Itoa(squares), strconv.Itoa(rotated)
}

// znjadz punkt
// dla kazdej pary
// spr czy jest druga para

func countRotatedSquares(m Matrix) int {
	totalCount := 0
	for y, row := range m {
		for x, thing := range row {
			if thing =='#' {
				totalCount += browsePairs(m, Position {X: x, Y: y})
			}
		}
	}
	return totalCount
}

func browsePairs(m Matrix, p Position) int {
	squareCount := 0
	for y := p.Y; y < len(m); y ++ {
		for x := p.X + 1; x < len(m); x++ {
			if m[y][x] == '#' {
				if isSquare(m, p, Position{X: x, Y: y}) {
					squareCount++
				}
			}
		}
	}
	return squareCount
}

func isSquare(m Matrix, topLeft Position, topRight Position) bool {
	xDiff := topRight.X - topLeft.X
	yDiff := topRight.Y - topLeft.Y

	bottomLeft := Position{X: topLeft.X - yDiff, Y: topLeft.Y + xDiff}
	bottomRight := Position{X: topRight.X - yDiff, Y: topRight.Y + xDiff}
	return m.hasTree(bottomLeft) && m.hasTree(bottomRight)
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

func (m Matrix) hasTree(p Position) bool {
	if p.X > len(m) -1 || p.Y > len(m) -1 || p.X < 0 || p.Y < 0 {
		return false
	}
	return m[p.Y][p.X] == '#'
}
