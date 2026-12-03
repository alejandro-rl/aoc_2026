package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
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

func calculateSteps(input string, startPosition rune) (stepCount int) {

	// Index position of waypoints will be used for the calculations.
	waypointOrder := "roygbv"
	waypointMap := make(map[rune]int)
	for i, char := range []rune(waypointOrder) {
		waypointMap[char] = i
	}

	// Count the steps.

	position := waypointMap[startPosition]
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

func maximizeSteps(input string, startPosition rune) (maxSteps int) {

	inputCount := make(map[rune]int)
	for _, char := range input {
		inputCount[char]++
	}

	possibleWaypoints := slices.Collect(maps.Keys(inputCount))
	maxSteps = 0

	for len(possibleWaypoints) > 0 {

		//Find the next waypoint that maximizes the number of steps.
		mostSteps := 0
		bestWaypointIndex := -1
		for i, waypoint := range possibleWaypoints {
			steps := calculateSteps(string(waypoint), startPosition)

			if steps >= mostSteps {
				mostSteps = steps
				bestWaypointIndex = i
			}
		}
		//Add the steps and the number of remaining repetitions of the found ways
		maxSteps += mostSteps

		bestWaypoint := possibleWaypoints[bestWaypointIndex]
		remaining := strings.Repeat(string(bestWaypoint), (inputCount[bestWaypoint] - 1))

		if len(remaining) > 0 {
			maxSteps += calculateSteps(remaining, bestWaypoint)

		}
		possibleWaypoints = slices.Delete(possibleWaypoints, bestWaypointIndex, bestWaypointIndex+1)
		startPosition = bestWaypoint

	}

	return maxSteps
}

func main() {
	var path = "./input.txt"
	input := readInput(path)

	// Part 1.
	answer := calculateSteps(input, 'r')
	fmt.Printf("Part 1 %d\n", answer)

	// Part 2.
	answer = maximizeSteps(input, 'r')
	fmt.Printf("Part 2 %d\n", answer)

}
