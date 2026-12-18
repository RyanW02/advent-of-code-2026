package main

import (
	"container/heap"
	"fmt"

	"github.com/RyanW02/advent-of-code-2026/common/pkg/input"
)

type Item struct {
	Value int
	Count int
}

type PriorityQueue struct {
	items           []Item
	mostCommonFirst bool
}

func newPriorityQueue(mostCommonFirst bool) *PriorityQueue {
	return &PriorityQueue{
		items:           make([]Item, 0),
		mostCommonFirst: mostCommonFirst,
	}
}

func (q PriorityQueue) Len() int {
	return len(q.items)
}

func (q PriorityQueue) Less(i, j int) bool {
	if q.mostCommonFirst {
		return q.items[i].Count > q.items[j].Count
	} else {
		return q.items[i].Count < q.items[j].Count
	}
}

func (q PriorityQueue) Swap(i, j int) {
	q.items[i], q.items[j] = q.items[j], q.items[i]
}

func (q *PriorityQueue) Push(x any) {
	(*q).items = append((*q).items, x.(Item))
}

func (q *PriorityQueue) Pop() any {
	old := (*q).items
	n := len(old)
	x := old[n-1]
	(*q).items = old[:n-1]
	return x
}

func main() {
	ints := input.ParseCommand(
		input.Map(
			input.Map(input.SplitLines, input.TrimWhitespaces),
			input.ParseInts))

	freq := make(map[int]int)
	for _, value := range ints {
		freq[value]++
	}

	var queue PriorityQueue
	for value, count := range freq {
		queue.items = append(queue.items, Item{
			Value: value,
			Count: count,
		})
	}

	mostCommonQueue := assembleQueue(freq, true)
	leastCommonQueue := assembleQueue(freq, false)

	fmt.Printf("Part 1: %d\n", multiplyTop3(mostCommonQueue))
	fmt.Printf("Part 2: %d\n", multiplyTop3(leastCommonQueue))
}

func assembleQueue(freq map[int]int, mostCommonFirst bool) *PriorityQueue {
	queue := newPriorityQueue(mostCommonFirst)
	for value, count := range freq {
		queue.items = append(queue.items, Item{
			Value: value,
			Count: count,
		})
	}

	heap.Init(queue)
	return queue
}

func multiplyTop3(queue *PriorityQueue) int {
	top3 := make([]int, 3)
	for i := 0; i < 3; i++ {
		top3[i] = heap.Pop(queue).(Item).Value
	}

	return top3[0] * top3[1] * top3[2]
}
