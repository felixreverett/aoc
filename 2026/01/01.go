package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func Map[T, V any](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}

type kv struct {
	Key   string
	Value int
}

func partA() int {

	input, err := os.ReadFile("01/input.txt")

	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}

	stringedInput := string(input)
	trimmedInput := strings.ReplaceAll(stringedInput, "\r", "")
	splitInput := strings.Split(trimmedInput, "\n")
	/*mappedInput := Map(splitInput, func(str string) int {
		value, _ := strconv.Atoi(str)
		return value
	})*/

	counts := make(map[string]int)

	for _, id := range splitInput {
		counts[id] += 1
	}

	// Copy results into a slice (maps are unordered)
	pairs := make([]kv, 0, len(counts))
	for key, value := range counts {
		pairs = append(pairs, kv{Key: key, Value: value})
	}

	// Sort descending in-situ
	slices.SortFunc(pairs, func(a, b kv) int {
		return b.Value - a.Value
	})

	firstThree := pairs[:3]

	solution := 1
	for _, id := range firstThree {
		keyAsInt, _ := strconv.Atoi(id.Key)
		solution *= keyAsInt
	}

	return solution
}

func main() {
	fmt.Println(partA())
}
