package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func readInput(path string) (input []int) {

	//Read file contents
	data, err := os.ReadFile(path)
	check(err)
	str := string(data)
	strList := strings.Split(str, "\n")
	input = make([]int, len(strList))

	for i, val := range strList {
		j, err := strconv.Atoi(val)
		check(err)
		input[i] = j
	}

	return input

}

func orderByMostCommon(input []int) (orderedIds []int) {

	// Create an empty map to store the IDs and how much they repeat
	// IDs will be used as keys
	idInstanceCount := make(map[int]int)
	for _, id := range input {
		count, ok := idInstanceCount[id]
		//First, check if ID is on the map. If not, add it with a count of 1
		// If it is - get the count and increment 1
		if !ok {
			idInstanceCount[id] = 1
		} else {
			idInstanceCount[id] = count + 1
		}
	}

	//Now get the list of unique keys from the map
	uniqueKeys := slices.Collect(maps.Keys(idInstanceCount))

	//Now, order the IDs from most common to last in a list
	//Iterate over the ID list, find the most repeated value, append to output, then delete from index list
	orderedIds = make([]int, 0, len(uniqueKeys))

	//Loop until uniqueKeys is empty
	for len(uniqueKeys) > 0 {
		best := 0
		for i, id := range uniqueKeys {
			if idInstanceCount[id] > idInstanceCount[uniqueKeys[best]] {
				best = i
			}
		}
		orderedIds = append(orderedIds, uniqueKeys[best])
		uniqueKeys = slices.Delete(uniqueKeys, best, best+1)
	}

	return orderedIds

}

func main() {
	var path = "./input.txt"
	input := readInput(path)

	ordered := orderByMostCommon(input)

	//Part 1
	result := 1

	for i := 0; i < 3; i++ {
		result *= ordered[i]
	}

	fmt.Printf("Part 1 Result: %d\n", result)

	//Part 2
	result = 1
	for i := len(ordered) - 1; i > (len(ordered) - 4); i-- {
		result *= ordered[i]
	}

	fmt.Printf("Part 2 Result: %d\n", result)

}
