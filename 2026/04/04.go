package main

import (
	"fmt"
	"os"
	"strings"
)

func checkStride(sequence string, stride int) bool {

	for position := 0; position < stride; position++ {

		var expected byte

		for i := position; i < len(sequence); i += stride {
			character := sequence[i]
			if character == '?' {
				continue
			}
			if expected == 0 {
				expected = character
			} else if character != expected {
				return false
			}
		}
	}
	return true
}

func getSequenceLength(sequence string) int {

	for stride := 1; stride <= len(sequence); stride++ {
		if checkStride(sequence, stride) {
			return stride
		}
	}
	return len(sequence)
}

func part1(barcodes []string) int {

	fewestRequiredInstructions := 0

	for _, barcode := range barcodes {
		fewestRequiredInstructions += getSequenceLength(barcode)
	}

	return fewestRequiredInstructions
}

func part2(barcode string) int {
	return getSequenceLength((barcode))
}

func main() {
	rawInput, err := os.ReadFile("04/input.txt")
	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}
	cleanedInput := strings.ReplaceAll(string(rawInput), "\r", "")
	splitInput := strings.Split(cleanedInput, "\n")
	unifiedInput := strings.ReplaceAll(cleanedInput, "\n", "")

	day4_1 := part1(splitInput)
	day4_2 := part2(unifiedInput)

	fmt.Printf("Part 1 solution: %d\n", day4_1)
	fmt.Printf("Part 2 solution: %d\n", day4_2)
}
