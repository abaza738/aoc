package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Item struct {
	Id        string
	Frequency int
}

func (item Item) String() string {
	return fmt.Sprintf("%v: %v", item.Id, item.Frequency)
}

func readInput() []string {
	file, err := os.ReadFile("./input.txt")

	if err != nil {
		log.Fatal("Unable to open input file")
	}

	return strings.Fields(string(file))
}

func main() {
	lines := readInput()
	freq := make(map[string]int)
	minHeap := MinHeap{}
	maxHeap := MaxHeap{}

	for _, line := range lines {
		freq[line] += 1
	}

	for id, f := range freq {
		minHeap.Insert(Item{Id: id, Frequency: f})
		maxHeap.Insert(Item{Id: id, Frequency: f})

		if len(minHeap) > 3 {
			minHeap.YeetRoot()
		}

		if len(maxHeap) > 3 {
			maxHeap.YeetRoot()
		}
	}

	firstPart := 1
	secondPart := 1

	for i := range 3 {
		oneId, _ := strconv.Atoi(minHeap[i].Id)
		twoId, _ := strconv.Atoi(maxHeap[i].Id)

		firstPart *= oneId
		secondPart *= twoId
	}

	fmt.Println("First part:", firstPart)
	fmt.Println("Second part:", secondPart)
}
