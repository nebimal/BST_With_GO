package main

import (
	"fmt"
	"sync"
	"time"
)

// WorkItem represents a pair of tree IDs to compare for structural equivalence
type WorkItem struct {
	id1 int
	id2 int
}

// BoundedBuffer implements a thread-safe bounded queue using sync.Mutex and sync.Cond
type BoundedBuffer struct {
	mu       sync.Mutex
	notFull  *sync.Cond
	notEmpty *sync.Cond
	buffer   []WorkItem
	capacity int
	size     int
	head     int
	tail     int
	closed   bool
}

func NewBoundedBuffer(capacity int) *BoundedBuffer {
	if capacity < 1 {
		capacity = 1
	}
	bb := &BoundedBuffer{
		buffer:   make([]WorkItem, capacity),
		capacity: capacity,
	}
	bb.notFull = sync.NewCond(&bb.mu)
	bb.notEmpty = sync.NewCond(&bb.mu)
	return bb
}

func (bb *BoundedBuffer) Push(item WorkItem) {
	bb.mu.Lock()
	defer bb.mu.Unlock()
	for bb.size == bb.capacity && !bb.closed {
		bb.notFull.Wait()
	}
	if bb.closed {
		return
	}
	bb.buffer[bb.tail] = item
	bb.tail = (bb.tail + 1) % bb.capacity
	bb.size++
	bb.notEmpty.Signal()
}

func (bb *BoundedBuffer) Pop() (WorkItem, bool) {
	bb.mu.Lock()
	defer bb.mu.Unlock()
	for bb.size == 0 && !bb.closed {
		bb.notEmpty.Wait()
	}
	if bb.size == 0 && bb.closed {
		return WorkItem{}, false
	}
	item := bb.buffer[bb.head]
	bb.head = (bb.head + 1) % bb.capacity
	bb.size--
	bb.notFull.Signal()
	return item, true
}

func (bb *BoundedBuffer) Close() {
	bb.mu.Lock()
	defer bb.mu.Unlock()
	bb.closed = true
	bb.notFull.Broadcast()
	bb.notEmpty.Broadcast()
}

func RunTreeComparisons(cfg Config, hashTable map[int][]int, treeRoots map[int]*Node, numTrees int) {
	if cfg.compWorkers <= 0 {
		return
	}

	// 1. Initialize adjacency matrix (matrix[i][j] = true if equivalent)
	matrix := make([][]bool, numTrees)
	for i := 0; i < numTrees; i++ {
		matrix[i] = make([]bool, numTrees)
		matrix[i][i] = true
	}

	// 2. Gather all pairs of trees that share hashes to compare
	var workItems []WorkItem
	for _, ids := range hashTable {
		if len(ids) > 1 {
			for i := 0; i < len(ids); i++ {
				for j := i + 1; j < len(ids); j++ {
					workItems = append(workItems, WorkItem{id1: ids[i], id2: ids[j]})
				}
			}
		}
	}

	// 3. Measure comparison time
	startTime := time.Now()

	if cfg.compWorkers == 1 {
		// Sequential comparison in main thread
		for _, item := range workItems {
			if areIdentical(treeRoots[item.id1], treeRoots[item.id2]) {
				matrix[item.id1][item.id2] = true
				matrix[item.id2][item.id1] = true
			}
		}
	} else {
		// Parallel comparison using bounded buffer and comp-workers
		buffer := NewBoundedBuffer(cfg.compWorkers)
		var wg sync.WaitGroup
		var matrixMu sync.Mutex

		// Spawn comparison workers
		for w := 0; w < cfg.compWorkers; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for {
					item, ok := buffer.Pop()
					if !ok {
						break
					}
					if areIdentical(treeRoots[item.id1], treeRoots[item.id2]) {
						matrixMu.Lock()
						matrix[item.id1][item.id2] = true
						matrix[item.id2][item.id1] = true
						matrixMu.Unlock()
					}
				}
			}()
		}

		// Push work items into the bounded buffer
		for _, item := range workItems {
			buffer.Push(item)
		}
		buffer.Close()
		wg.Wait()
	}

	compareElapsed := time.Since(startTime).Seconds()
	fmt.Printf("compareTreeTime: %.6f\n", compareElapsed)

	// 4. Extract connected components and print groups
	groups := findEquivalenceGroups(matrix, numTrees)
	for idx, group := range groups {
		fmt.Printf("group %d:", idx)
		for _, id := range group {
			fmt.Printf(" %d", id)
		}
		fmt.Println()
	}
}

// Helper to find equivalence classes from adjacency matrix
func findEquivalenceGroups(matrix [][]bool, numTrees int) [][]int {
	visited := make([]bool, numTrees)
	var groups [][]int

	for i := 0; i < numTrees; i++ {
		if !visited[i] {
			var group []int
			queue := []int{i}
			visited[i] = true

			for len(queue) > 0 {
				curr := queue[0]
				queue = queue[1:]
				group = append(group, curr)

				for j := 0; j < numTrees; j++ {
					if matrix[curr][j] && !visited[j] {
						visited[j] = true
						queue = append(queue, j)
					}
				}
			}

			if len(group) > 1 {
				groups = append(groups, group)
			}
		}
	}
	return groups
}