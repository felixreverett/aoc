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
			if input[row][col] == '#' {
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

	fmt.Printf(
		"Advent of Code 2026 Day 2 Solutions\n"+
			"Part One: %d (%s)\n", day3_1, stop_1)
}
