package main

import (
	"fmt"
	"os"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func readInput(path string) (input string) {
	data, err := os.ReadFile(path)
	check(err)
	input = string(data)
	return input
}

func calculateSteps(input string) (stepCount int) {
	waypointOrder := "roygbv"

	// Index position of waypoints will be used for the calculations.
	waypointMap := make(map[rune]int)
	for i, char := range []rune(waypointOrder) {
		waypointMap[char] = i
	}

	// Count the steps.

	// Start position is r.
	position := waypointMap['r']
	for _, nextWaypoint := range input {
		nextPosition := waypointMap[nextWaypoint]

		stepCount += nextPosition - position

		if nextPosition <= position {
			// Deal with rotations.
			stepCount += len(waypointMap)
		}

		position = nextPosition

	}

	return stepCount

}

func main() {
	var path = "./input.txt"
	input := readInput(path)

	// Part 1.
	answer := calculateSteps(input)
	fmt.Printf("%d\n", answer)
}
