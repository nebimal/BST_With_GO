package main

import (
	"fmt"
//	"log"
)

func main() {
    // 1. Parse cmd line flags
	cfg, ok := argparse()
	if !ok {
		return
	}
	fmt.Println(cfg)
	// 2. Read Input File
	bstDatasets := readInputFile(cfg.inputFile)

	// Keep track of the root node for each Tree ID to compare later.
	treeRoots := make(map[int]*Node)
	hashTable := make(map[string][]int)

	// 3. Loop through each dataset to build BSTs and generate hashes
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

	// 4. Equivalence verification result
	equivalentResult(hashTable, treeRoots)

}

// Checks hashes and performs deep tree comparisons
func equivalentResult(hashTable map[string][]int, treeRoots map[int]*Node) {
	fmt.Println("\n--- Final Tree Equivalence Results ---")

	for hash, ids := range hashTable {
		if len(ids) == 1 {
			// Only one tree has this hash—it's uniquely its own equivalence group
			fmt.Printf("Tree ID %d is unique (Hash: %s)\n", ids[0], hash)
		} else {
			// Multiple trees share the same hash; perform deep comparison
			fmt.Printf("Potential matches found for Hash [%s] among IDs: %v\n", hash, ids)
			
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