package main

func main() {

    // 1. Parse cmd line flags
	cfg, ok := argparse()
	if !ok {
		return
	}

	// 2. Read Input File
	bstDatasets := readInputFile(cfg.inputFile)

	// 3. Run the concurrent hashing and data pipeline
	hashTable, treeRoots, numTrees := RunPipeline(cfg, bstDatasets)

	// 4. Run tree comparisons
	RunTreeComparisons(cfg, hashTable, treeRoots, numTrees)

}