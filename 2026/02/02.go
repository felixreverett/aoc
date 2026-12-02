package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

func calculateDistance(input string) int {

	rules := map[string]int{
		"rr": 6, "ro": 1, "ry": 2, "rg": 3, "rb": 4, "rv": 5,
		"or": 5, "oo": 6, "oy": 1, "og": 2, "ob": 3, "ov": 4,
		"yr": 4, "yo": 5, "yy": 6, "yg": 1, "yb": 2, "yv": 3,
		"gr": 3, "go": 4, "gy": 5, "gg": 6, "gb": 1, "gv": 2,
		"br": 2, "bo": 3, "by": 4, "bg": 5, "bb": 6, "bv": 1,
		"vr": 1, "vo": 2, "vy": 3, "vg": 4, "vb": 5, "vv": 6,
	}

	total := 0
	previous := "r"

	for x := 0; x < len(input); x++ {
		nextVal := string(input[x])
		lookupKey := previous + nextVal
		lookupValue := rules[lookupKey]
		total += lookupValue
		previous = nextVal
	}

	return total
}

func part1(input string) int {
	return calculateDistance(input)
}

func part2(input string) int {
	sortRules := map[rune]int{
		'r': 1, 'v': 2, 'b': 3, 'g': 4, 'y': 5, 'o': 6,
	}

	runes := []rune(input)

	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(sortRules[a], sortRules[b])
	})

	sortedInput := string(runes)

	return calculateDistance(sortedInput)
}

func main() {

	input, err := os.ReadFile("02/input.txt")

	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}

	stringedInput := string(input)
	trimmedInput := strings.ReplaceAll(stringedInput, "\r", "")

	start_1 := time.Now()
	day2_1 := part1(trimmedInput)
	stop_1 := time.Since(start_1)

	start_2 := time.Now()
	day2_2 := part2(trimmedInput)
	stop_2 := time.Since(start_2)

	fmt.Printf(
		"Advent Of Code 2026 Day 1 Solutions\n"+
			"Part One: %d (%s)\n"+
			"Part Two: %d (%s)\n", day2_1, stop_1, day2_2, stop_2)
}
