package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
    // 1. Parse cmd line flags
	cfg, ok := argparse()
	if !ok {
		return
	}
	
	// 2. Read Input File
	bstDatasets := readInputFile(cfg.inputFile)

	// Keep track of the root node for each Tree ID to compare later.
	treeRoots := make(map[int]*Node)
	hashTable := make(map[int][]int)

	// 3. Parallel Hash Computation
	startTime := time.Now()

	var wg sync.WaitGroup
	var mu sync.Mutex

	// Sequential Baseline
	if cfg.hashWorkers == 1 {
		// Loop through each dataset to build BSTs and generate hashes
		for id, values := range bstDatasets {
			var root *Node
			
			// Insert each value into the BST in order.
			for _, val := range values {
				root = Insert(root, val)
			}
			// Save root reference by ID
			treeRoots[id] = root
			// Generate hash using in-order traversal.
			treeHash := generateHash(root)
			// Store the tree ID under its corresponding hash.
			hashTable[treeHash] = append(hashTable[treeHash], id)
		}
	} else {
		// Concurrent hashing with multiple hash-workers
		for w := 0; w < cfg.hashWorkers; w++ {
			wg.Add(1)
			go func(workerID int) {
				defer wg.Done()
				// Each worker processes trees assigned to it using stride distribution
				for i := workerID; i < len(bstDatasets); i += cfg.hashWorkers {
					values := bstDatasets[i]
					var root *Node
					for _, val := range values {
						root = Insert(root, val)
					}

					hash := generateHash(root)

					// Safely update shared maps using a mutex lock
					mu.Lock()
					treeRoots[i] = root
					hashTable[hash] = append(hashTable[hash], i)
					mu.Unlock()
				}
			}(w)
		}
		// Synchronize: wait for all hash-workers to finish
		wg.Wait()
	}


	// Measure elapsed time strictly after synchronization
	hashElapsed := time.Since(startTime).Seconds()
	fmt.Printf("hashTime: %.6f\n", hashElapsed)

	// If data-workers were not specified stop here
	if cfg.dataWorkers == 0 {
		return
	}

	// 4. Equivalence verification result
	// equivalentResult(hashTable, treeRoots)

}

// Checks hashes and performs deep tree comparisons
func equivalentResult(hashTable map[int][]int, treeRoots map[int]*Node) {
	fmt.Println("\n--- Final Tree Equivalence Results ---")

	for hash, ids := range hashTable {
		if len(ids) == 1 {
			// Only one tree has this hash—it's uniquely its own equivalence group
			fmt.Printf("Tree ID %d is unique (Hash: %d)\n", ids[0], hash)
		} else {
			// Multiple trees share the same hash; perform deep comparison
			fmt.Printf("Potential matches found for Hash [%d] among IDs: %v\n", hash, ids)
			
			for i := 0; i < len(ids); i++ {
				for j := i + 1; j < len(ids); j++ {
					id1 := ids[i]
					id2 := ids[j]
					
					isEqual := areIdentical(treeRoots[id1], treeRoots[id2])
					if isEqual {
						fmt.Printf("  -> Tree ID %d and Tree ID %d are TRULY EQUIVALENT\n", id1, id2)
					} else {
						fmt.Printf("  -> Tree ID %d and Tree ID %d have matching hashes but DIFFERENT structures\n", id1, id2)
					}
				}
			}
		}
	}
}