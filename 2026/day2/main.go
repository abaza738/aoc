package main

import (
	"aoc2026/utils"
	"fmt"
)

func main() {
	waypoints := []string{"r", "o", "y", "g", "b", "v"}
	input := utils.ReadLines("input.txt")
	program := input[0]
	steps := 0
	currentIndex := 0

	for _, nextPoint := range program {
		currentIndex = (currentIndex + 1) % len(waypoints)
		steps += 1
		for waypoints[currentIndex] != string(nextPoint) {
			currentIndex = (currentIndex + 1) % len(waypoints)
			steps += 1
		}
	}

	fmt.Println("Part 1:", steps)
}
