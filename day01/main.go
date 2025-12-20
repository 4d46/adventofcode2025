package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func main() {
	// Initialize tumbler position to 50 and zero count to 0
	var tumblerPosition int = 50
	var zeroCount int = 0
	var passZeroCount int = 0
	// instructions := loadInput("example00.txt")
	// instructions := loadInput("example01.txt")
	instructions := loadInput("input01.txt")

	// Loop through each instruction
	for _, instruction := range instructions {
		var instructionSteps int
		if instruction.TurnDirection == 'R' {
			instructionSteps = instruction.Steps
		} else if instruction.TurnDirection == 'L' {
			instructionSteps = -instruction.Steps
		} else {
			log.Fatalf("invalid turn direction: %c", instruction.TurnDirection)
		}
		for instructionSteps != 0 {
			if instructionSteps > 0 {
				tumblerPosition++
				instructionSteps--
			} else if instructionSteps < 0 {
				tumblerPosition--
				instructionSteps++
			}
			// There are only 99 positions on the tumbler, so wrap around if necessary
			if tumblerPosition > 99 {
				tumblerPosition = 0
			} else if tumblerPosition < 0 {
				tumblerPosition = 99
			}
			// Count how many times the tumbler hits position 0
			if tumblerPosition == 0 {
				passZeroCount++
			}
		}
		if tumblerPosition == 0 {
			zeroCount++
		}
	}

	fmt.Printf("Tumbler hit position 0 a total of %d times\n", zeroCount)
	fmt.Printf("Tumbler passed position 0 a total of %d times\n", passZeroCount)
}

// Function that loads input data from a file, specified by a filename.
// Each instruction is on a separate line
// Each line is of the format "R1" or "L29"
// The first character is the direction to turn (R or L)
// The remaining characters are the number of steps to take in that direction
// Returns a slice of structs representing the instructions
func loadInput(filename string) []Instruction {
	result := []Instruction{}
	// Open file and read a line at a time
	// Open the file
	file, err := os.Open(filename)
	if err != nil {
		log.Fatalf("failed to open file: %s", err)
	}
	defer file.Close()

	// Parse each line into an Instruction struct
	// Append each struct to a slice
	// Create a new scanner to read the file line by line
	scanner := bufio.NewScanner(file)

	// Loop through the file and read each line
	for scanner.Scan() {
		line := scanner.Text() // Get the line as a string
		// Skip empty lines
		if line == "" {
			continue
		}
		// Convert steps string to int
		var steps int
		_, err := fmt.Sscanf(line[1:], "%d", &steps)
		if err != nil {
			log.Fatalf("failed to parse steps from line %s: %s", line, err)
		}
		// Create Instruction struct and append to result slice
		lineInstruction := Instruction{
			TurnDirection: rune(line[0]),
			Steps:         steps,
		}
		result = append(result, lineInstruction)
	}

	// Check for errors during the scan
	if err := scanner.Err(); err != nil {
		log.Fatalf("error reading file: %s", err)
	}

	return result
}

type Instruction struct {
	TurnDirection rune
	Steps         int
}
