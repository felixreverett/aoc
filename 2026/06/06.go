package main

import (
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

type Light struct {
	numConnections int
	connections    map[int]bool
	depth          int
}

type Coords struct {
	row int
	col int
}

type CoordLight struct {
	light  Light
	coords Coords
}

// ============================================================
//
//	 fn part1()
//	 Takes a collection of every Light, and returns the depth
//		of the light in the centre of the grid.
//	 Add all edge Lights (those with < 4 connections) to a
//		breadth-first queue.
//	 Process this queue, incrementing depth for new Lights and
//		using the visited hashmap to prevent revisits.
//	 Iterate through the grid one last time to find the highest
//		depth.
//	 Takes O(3n) = O(n) time
//
// ============================================================
func part1(grid map[int]Light) int {

	// Create queue and simple visited tracker
	var visited = make(map[int]bool)
	var queue []int

	for val, light := range grid {
		if len(light.connections) < 4 {
			light.depth = 0
			grid[val] = light
			queue = append(queue, val)
		}
	}

	// Iterate through the queue
	for len(queue) > 0 {

		nextLightKey := queue[0]
		nextLightVal := grid[nextLightKey]
		queue = queue[1:]

		visited[nextLightKey] = true

		for val := range nextLightVal.connections {

			light := grid[val]

			// Update the depth
			light.depth = min(light.depth, nextLightVal.depth+1)

			if !visited[val] {
				grid[val] = light
				queue = append(queue, val)
			}
		}
	}

	highestDepth := 0
	bestId := -1

	for id, light := range grid {
		if light.depth > highestDepth {
			highestDepth = light.depth
			bestId = id
		}
	}

	return bestId
}

// ============================================================
// fn part2()
// Start at any of the 4 corners and set one coordinate to 0,0
// Only one of its connected Lights will have 3 neighbours and
// not 4. Set that neighbour to 0,1, then that neighbour will
// only have 1 uncoordinated neighbour with 3 connections, so
// can repeat until I get to next corner.
// Next corner I can get to, start going down instead: n,1...
// Once I'm back to first corner, what next?
// Turn right again (1,1) and only choose the neighbour which
// already has a Light with given coordinates.
// Keep walking until I get to the centre.
//
// Alternatively, I can find any first corner, use that same
// logic to walk across the first row, then go back to that
// first corner to start the second row
// ============================================================
func part2(grid map[int]Light) int {

	coordinatesMap := make(map[int]Coords)

	var queue []int

	// Find any corner light, then break
	for val, light := range grid {
		if len(light.connections) < 3 {
			queue = append(queue, val)
			break
		}
	}

	fmt.Printf("Queue contains %d items\n", len(queue)) // debug

	currCoords := Coords{row: 0, col: 0}

	// Treat the first corner Light separately
	firstCorner := queue[0]
	queue = queue[1:]
	coordinatesMap[firstCorner] = currCoords
	currCoords.col++

	// Get the first Light's two connections. One will start the top row,
	// the other will start the next row
	firstCornerChildren := slices.Collect(maps.Keys(grid[firstCorner].connections))
	child1 := firstCornerChildren[0]
	child2 := firstCornerChildren[1]
	queue = append(queue, child1)

	// Populate the first row into the coordinatesMap
	for len(queue) > 0 {
		nextObj := queue[0]
		queue = queue[1:]
		coordinatesMap[nextObj] = currCoords

		// Find the Light that is not in coordinatesMap and has <4 neighbours
		for _, val := range grid[nextObj].connections {

		}
	}

	return 0
}

func ensureLight(grid map[int]Light, id int) {
	if grid[id].connections == nil {
		entry := grid[id]
		entry.connections = make(map[int]bool)
		entry.depth = math.MaxInt
		grid[id] = entry
	}
}

// ============================================================
//
//	fn buildGrid()
//	Returns a map of Lights keyed by map number. The map is
//	used to guarantee uniqueness, as Lights on the grid can be
//	referenced more than once in the input.
//
// ============================================================
func buildGrid(parsed []string) map[int]Light {

	Grid := make(map[int]Light)

	// 1 Iterate through all lines of the input
	for _, line := range parsed {

		// 2 Split the input into a Light and its connected Lights
		splitInput := strings.Split(line, "-")
		key, _ := strconv.Atoi(splitInput[0])
		var connectedLights []int

		for _, light := range strings.Split(splitInput[1], ",") {
			connectedLight, _ := strconv.Atoi(light)
			connectedLights = append(connectedLights, connectedLight)
		}

		// 3 Ensure all lights are initialised on the grid. For the
		//   key value in particular, ensure its connectedLights are
		//   also recorded in this step.
		ensureLight(Grid, key)

		for _, light := range connectedLights {

			ensureLight(Grid, light)
			Grid[key].connections[light] = true
			Grid[light].connections[key] = true
		}
	}

	return Grid
}

func parseInput(filename string) []string {

	file, err := os.ReadFile(filename)

	if err != nil {
		panic(fmt.Errorf("Failed to load file: %w", err))
	}

	parsed := strings.Split(strings.ReplaceAll(string(file), "\r", ""), "\n")

	return parsed
}

func main() {

	input := parseInput("06/input.txt")

	grid := buildGrid(input)

	start_1 := time.Now()
	day6_1 := part1(grid)
	stop_1 := time.Since(start_1)

	start_2 := time.Now()
	day6_2 := part2(grid)
	stop_2 := time.Since(start_2)

	fmt.Printf("Advent of Code 2026 Day 5 Solutions\n"+
		"Part One: %d (%s)\n"+
		"Part Two: %d (%s)\n", day6_1, stop_1, day6_2, stop_2)
}
