package main

import (
	"log"
	"slices"
)

type MaxHeap []Item

func (h *MaxHeap) ParentIndex(index int) int {
	return (index - 1) / 2
}

func (h *MaxHeap) Parent(index int) Item {
	parentIndex := (*h).ParentIndex(index)
	if parentIndex < 0 {
		log.Fatal("[MinHeap] Invalid parent index access attempt: accessing parent of", index)
	}
	return (*h)[parentIndex]
}

func (h *MaxHeap) Peek() Item {
	if len(*h) == 0 {
		log.Fatal("[MaxHeap] Accessing empty heap")
	}
	return (*h)[0]
}

func (h *MaxHeap) Swap(fromIndex int, toIndex int) {
	temp := (*h)[fromIndex]
	(*h)[fromIndex] = (*h)[toIndex]
	(*h)[toIndex] = temp
}

func (h *MaxHeap) Insert(x Item) {
	*h = append(*h, x)
	h.Heapify()
}

func (h *MaxHeap) YeetRoot() {
	*h = slices.Delete(*h, 0, 1)
	h.Heapify()
}

func (h *MaxHeap) Heapify() {
	index := len((*h)) - 1
	for (*h).ParentIndex(index) >= 0 && (*h).Parent(index).Frequency < (*h)[index].Frequency {
		(*h).Swap((*h).ParentIndex(index), index)
		index = (*h).ParentIndex(index)
	}
}
