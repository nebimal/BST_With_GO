package main

import (
	"fmt"
)

func main() {

    // 1. Parse cmd line flags
	cfg, ok := argparse()
	if !ok {
		return
	}

	// 2. Read Input File
	bstDatasets := readInputFile(cfg.inputFile)

	// 3. Run the concurrent hashing and data pipeline
	RunPipeline(cfg, bstDatasets)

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