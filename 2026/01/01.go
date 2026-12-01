package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type kv struct {
	Key   string
	Value int
}

func dayone(isPartA bool) int {

	input, err := os.ReadFile("01/input.txt")

	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}

	stringedInput := string(input)
	trimmedInput := strings.ReplaceAll(stringedInput, "\r", "")
	splitInput := strings.Split(trimmedInput, "\n")
	counts := make(map[string]int)

	for _, id := range splitInput {
		counts[id] += 1
	}

	// Copy results into a slice (maps are unordered)
	pairs := make([]kv, 0, len(counts))
	for key, value := range counts {
		pairs = append(pairs, kv{Key: key, Value: value})
	}

	// Sort in-situ
	if isPartA {
		slices.SortFunc(pairs, func(a, b kv) int {
			return b.Value - a.Value
		})
	} else {
		slices.SortFunc(pairs, func(a, b kv) int {
			return a.Value - b.Value
		})
	}

	firstThree := pairs[:3]

	solution := 1
	for _, id := range firstThree {
		keyAsInt, _ := strconv.Atoi(id.Key)
		solution *= keyAsInt
	}

	return solution
}

func main() {
	start_1 := time.Now()
	day1_1 := dayone(true)
	stop_1 := time.Since(start_1)

	start_2 := time.Now()
	day1_2 := dayone(false)
	stop_2 := time.Since(start_2)

	fmt.Printf(
		"Advent Of Code 2026 Day 1 Solutions\n"+
			"Part One: %d (%s)\n"+
			"Part Two: %d (%s)\n", day1_1, stop_1, day1_2, stop_2)
}
