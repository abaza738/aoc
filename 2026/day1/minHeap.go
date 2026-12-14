package main

type MinHeap []Item

func (h MinHeap) less(a, b int) bool {
	return h[a].Frequency < h[b].Frequency
}

func (h *MinHeap) Insert(item Item) {
	*h = append(*h, item)
	items := *h
	node := len(items) - 1
	for node > 0 {
		parent := (node - 1) / 2
		if !items.less(node, parent) {
			break
		}
		items[node], items[parent] = items[parent], items[node]
		node = parent
	}
}

func (h *MinHeap) YeetRoot() {
	items := *h
	size := len(items) - 1
	items[0] = items[size]
	items = items[:size]
	node := 0
	for {
		child := 2*node + 1
		if child >= size {
			break
		}
		if child+1 < size && items.less(child+1, child) {
			child++
		}
		if !items.less(child, node) {
			break
		}
		items[node], items[child] = items[child], items[node]
		node = child
	}
	*h = items
}
