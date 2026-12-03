package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func part1(input [][]rune) int {

	numberOfSquares := 0

	boundingDimension := max(len(input), len(input[0]))

	for row := 0; row < boundingDimension; row++ {
		for col := 0; col < boundingDimension; col++ {
			// Consider this the top-left corner and start searching for squares
			if input[row][col] == '#' {
				// Use max to ensure we don't exceed the bounds of the array
				maxVal := max(row, col)
				for otherCorner := 1; maxVal+otherCorner < boundingDimension; otherCorner++ {
					if input[row+otherCorner][col+otherCorner] == '#' &&
						input[row+otherCorner][col] == '#' &&
						input[row][col+otherCorner] == '#' {
						numberOfSquares++
					}
				}
			}
		}
	}

	return numberOfSquares
}

func isInBounds(row, col, bound int) bool {
	return row >= 0 && row < bound && col >= 0 && col < bound
}

func part2(input [][]rune) int {

	numberOfSquares := 0

	boundingDimension := max(len(input), len(input[0]))

	for rFirst := 0; rFirst < boundingDimension; rFirst++ {
		for cFirst := 0; cFirst < boundingDimension; cFirst++ {
			if input[rFirst][cFirst] == '#' {
				// ============================================================
				// This time, if an initial '#' is found, consider this our
				// topLeft corner. I'm going to consider every next '#' that is
				// greater than our topLeft value's row and col.
				// ============================================================
				for rSecond := rFirst; rSecond < boundingDimension; rSecond++ {
					for cSecond := cFirst; cSecond < boundingDimension; cSecond++ {
						if input[rSecond][cSecond] == '#' && (rSecond != rFirst && cSecond != cFirst) {
							// ============================================================
							// If a 2nd '#' is found, and it's not the same as the first,
							// then use the difference between the two values to get the
							// other two corners.
							// ============================================================
							rowDiff := rSecond - rFirst
							colDiff := cSecond - cFirst

							rThird := rSecond + colDiff
							cThird := cSecond - rowDiff

							rFourth := rThird - rowDiff
							cFourth := cThird - colDiff

							// ============================================================
							// Check that these new values are in bounds.
							// If they are, then check if they contain '#'s.
							// If they do, it's a square!
							// ============================================================

							if isInBounds(rThird, cThird, boundingDimension) &&
								isInBounds(rFourth, cFourth, boundingDimension) &&
								input[rThird][cThird] == '#' &&
								input[rFourth][cFourth] == '#' {
								numberOfSquares++
							}
						}
					}
				}
			}
		}
	}

	return numberOfSquares + part1(input)
}

func main() {
	input, err := os.ReadFile("03/input.txt")
	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}

	stringedInput := string(input)
	trimmedInput := strings.ReplaceAll(stringedInput, "\r", "")
	rows := strings.Split(trimmedInput, "\n")

	var finalGrid [][]rune

	for _, row := range rows {
		finalGrid = append(finalGrid, []rune(row))
	}

	start_1 := time.Now()
	day3_1 := part1(finalGrid)
	stop_1 := time.Since(start_1)

	start_2 := time.Now()
	day3_2 := part2(finalGrid)
	stop_2 := time.Since(start_2)

	fmt.Printf(
		"Advent of Code 2026 Day 2 Solutions\n"+
			"Part One: %d (%s)\n"+
			"Part Two: %d (%s)\n", day3_1, stop_1, day3_2, stop_2)
}
