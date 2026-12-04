package y2018

import (
	"aoc-golang/util"
	"fmt"
	"strconv"
	"strings"
)

func init() {
	Days[3] = day03
}

func day03(input string) (string, string) {
	lines := util.Lines(input)
	claims := make([]claim, 0, len(lines))
	for _, line := range lines {
		claim, err := parseClaim(line)
		if err != nil {
			return "cannot parse", "cannot parse"
		}
		claims = append(claims, claim)
	}
	fabric := make([][]int, 1000)
	for i := range fabric {
		fabric[i] = make([]int, 1000)
	}

	return strconv.Itoa(countOverlap(claims, fabric)), strconv.Itoa(findGoodClaim(fabric, claims))
}

func countOverlap(claims []claim, fabric [][]int) int {

	for _, claim := range claims {
		markPresence(fabric, claim)
	}

	return countOverlaps(fabric)
}

func countOverlaps(fabric fabric) int {
	overlaps := 0
	for y := 0; y < len(fabric); y++ {
		for x := 0; x < len(fabric); x++ {
			if fabric[y][x] < 0 {
				overlaps++
			}
		}
	}
	return overlaps
}

func findGoodClaim(fabric fabric, claims []claim) int {
	for _, claim := range claims {
		if isGood(fabric, claim) {
			return claim.id
		}
	}
	return -1
}

func isGood(fabric fabric, claim claim) bool {
	for y := claim.yOffset; y < claim.yOffset+claim.height; y++ {
		for x := claim.xOffset; x < claim.xOffset+claim.width; x++ {
			if fabric[y][x] != claim.id {
				return false
			}
		}
	}
	return true
}

func markPresence(fabric fabric, claim claim) {
	for y := claim.yOffset; y < claim.yOffset+claim.height; y++ {
		for x := claim.xOffset; x < claim.xOffset+claim.width; x++ {
			if fabric[y][x] == 0 {
				fabric[y][x] = claim.id
			} else {
				fabric[y][x] = -1
			}
		}
	}
}

type claim struct {
	id      int
	xOffset int
	yOffset int
	width   int
	height  int
}

type fabric [][]int

func parseClaim(line string) (claim, error) {
	var c claim
	_, err := fmt.Sscanf(line, "#%d @ %d,%d: %dx%d", &c.id, &c.xOffset, &c.yOffset, &c.width, &c.height)
	if err != nil {
		return claim{}, fmt.Errorf("invalid claim %q: %w", line, err)
	}
	return c, nil
}

func printFabric(fabric [][]int) {
	maxY, maxX := -1, -1
	for y, row := range fabric {
		for x, v := range row {
			if v > 0 {
				if y > maxY {
					maxY = y
				}
				if x > maxX {
					maxX = x
				}
			}
		}
	}
	if maxY == -1 {
		fmt.Println("(empty fabric)")
		return
	}

	endY := min(maxY+2, len(fabric))
	var sb strings.Builder
	for y := 0; y < endY; y++ {
		endX := min(maxX+2, len(fabric[y]))
		for x := 0; x < endX; x++ {
			v := fabric[y][x]
			switch {
			case v == 0:
				sb.WriteByte('.')
			case v < 10:
				sb.WriteByte(byte('0' + v))
			default:
				sb.WriteByte('+')
			}
		}
		sb.WriteByte('\n')
	}
	fmt.Print(sb.String())
}
