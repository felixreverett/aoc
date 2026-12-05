package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const (
	APP int = iota // Append value
	MUL            // Multiply number
	DIV            // Divide number
	MOV            // Replace all of one number with another
	OCT            // Convert to base 8
	DEL            // remove rightmost digit (same as DIV 10)
	REM            // make no change to the number
)

type instruction struct {
	Button int
	First  int
	Second int
}

func switchInstruction(microwaveNumber int, i instruction) int {
	fmt.Printf("> Taking number: %d with instruction %d\n", microwaveNumber, i.Button)
	switch i.Button {
	case APP:
		microwaveNumber, _ = strconv.Atoi(strconv.Itoa(microwaveNumber) + strconv.Itoa(i.First))
	case MUL:
		microwaveNumber *= i.First
	case DIV:
		microwaveNumber /= i.First
	case MOV:
		microwaveNumber, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(microwaveNumber), strconv.Itoa(i.First), strconv.Itoa(i.Second)))
	case OCT:
		microwaveNumber, _ = strconv.Atoi(strconv.FormatInt(int64(microwaveNumber), 8))
	case DEL:
		microwaveNumber = microwaveNumber / 10
	case REM:
	default:
		break
	}
	fmt.Printf("> Returning number: %d\n", microwaveNumber)
	return microwaveNumber
}

func buildInstruction(instr string) instruction {

	appRe := regexp.MustCompile(`^\[(\d)\]$`)
	mulRe := regexp.MustCompile(`^\[\*(\d)\]$`)
	divRe := regexp.MustCompile(`^\[/(\d)\]$`)
	movRe := regexp.MustCompile(`^\[(\d)->(\d)\]$`)

	switch {
	// OCT
	case instr == "[oct]":
		return instruction{Button: OCT}
		// DEL
	case instr == "[bksp]":
		return instruction{Button: DEL}
		// APP
	case appRe.MatchString(instr):
		firstVal, _ := strconv.Atoi(string(instr[1]))
		return instruction{Button: APP, First: firstVal}
	// MUL
	case mulRe.MatchString(instr):
		firstVal, _ := strconv.Atoi(string(instr[2]))
		return instruction{Button: MUL, First: firstVal}
	// DIV
	case divRe.MatchString(instr):
		firstVal, _ := strconv.Atoi(string(instr[2]))
		return instruction{Button: DIV, First: firstVal}
	// MOV
	case movRe.MatchString(instr):
		firstVal, _ := strconv.Atoi(string(instr[1]))
		secondVal, _ := strconv.Atoi(string(instr[4]))
		return instruction{Button: MOV, First: firstVal, Second: secondVal}
	// REM
	default:
		return instruction{Button: REM}
	}
}

func formatInput(input []string) []instruction {

	var instructionSet []instruction

	for _, instr := range input {
		newInstruction := buildInstruction(instr)
		instructionSet = append(instructionSet, newInstruction)
	}

	return instructionSet
}

func part1(instructions []instruction) int {

	// This will store all unique numbers
	uniqueNumbers := make(map[int]int)

	for _, i := range instructions {
		microwaveNumber := 0
		microwaveNumber = switchInstruction(microwaveNumber, i)
		for _, i := range instructions {
			microwaveNumberB := switchInstruction(microwaveNumber, i)
			for _, i := range instructions {
				microwaveNumberC := switchInstruction(microwaveNumberB, i)
				uniqueNumbers[microwaveNumberC]++
			}
		}
	}

	sum := 0
	for k := range uniqueNumbers {
		sum += k
	}

	return sum
}

func main() {
	rawInput, err := os.ReadFile("05/input.txt")
	if err != nil {
		panic(fmt.Errorf("Failed to read file: %w", err))
	}
	cleanedInput := strings.ReplaceAll(string(rawInput), "\r", "")
	splitInput := strings.Split(cleanedInput, " ")
	instructionSet := formatInput(splitInput)

	for _, i := range instructionSet {
		fmt.Printf("Reading instruction %d: %d and %d\n", i.Button, i.First, i.Second)
	}

	day5_1 := part1(instructionSet)
	fmt.Printf("Day 5 Part 1 solution: %d", day5_1)
}
