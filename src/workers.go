package main

import (
	"fmt"
	"sync"
	"time"
)

// HashResult holds the computed hash, tree ID, and root node to pass through channels
type HashResult struct {
	id   int
	hash int
	root *Node
}

// RunPipeline manages the execution flow based on command-line worker flags
func RunPipeline(cfg Config, bstDatasets [][]int) (map[int][]int, map[int]*Node, int) {
	var hashTable map[int][]int
	var treeRoots map[int]*Node
	var hashTime, groupTime float64

	startTime := time.Now()
	
	if cfg.dataWorkers == 0 {
		// Case 1: Hash-Only Measurement (-data-workers = 0)
		hashTime = runHashOnly(cfg, bstDatasets, startTime)
		fmt.Printf("hashTime: %f\n", hashTime)
		return nil, nil, len(bstDatasets)
	}

	

	if cfg.hashWorkers == 1 {
		// Case 2: Sequential Baseline
		hashTable, treeRoots, hashTime, groupTime = runSequential(bstDatasets, startTime)
	} else if cfg.dataWorkers == 1 {
		// Case 3: Channel Manager Implementation (-data-workers = 1)
		hashTable, treeRoots, hashTime, groupTime = runChannelManager(cfg, bstDatasets, startTime)
	} else if cfg.dataWorkers > 1 && cfg.dataWorkers == cfg.hashWorkers {
		// Case 4: Mutex Lock Implementation (-data-workers == hash-workers > 1)
		hashTable, treeRoots, hashTime, groupTime = runMutexWorkers(cfg, bstDatasets, startTime)
	} else if cfg.hashWorkers > cfg.dataWorkers && cfg.dataWorkers > 1 {
		// Case 5: Fine-Grained Synchronization (-hash-workers=i -data-workers=j where i > j > 1)
		hashTable, treeRoots, hashTime, groupTime = runFineGrainedWorkers(cfg, bstDatasets, startTime)
	}

	// Print hash groups for data-worker runs
	fmt.Printf("hashTime: %f\n", hashTime)
	fmt.Printf("hashGroupTime: %f\n", groupTime)
	printHashGroups(hashTable)

	return hashTable, treeRoots, len(bstDatasets)
}

/************************************************************
*     CASE 1: Hash-Only Measurement (-data-workers = 0)     *
************************************************************/
func runHashOnly(cfg Config, bstDatasets [][]int, startTime time.Time) (float64) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	treeRoots := make(map[int]*Node)
	hashTable := make(map[int][]int)

	for w := 0; w < cfg.hashWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := workerID; i < len(bstDatasets); i += cfg.hashWorkers {
				values := bstDatasets[i]
				var root *Node
				for _, val := range values {
					root = Insert(root, val)
				}
				hash := generateHash(root)

				mu.Lock()
				treeRoots[i] = root
				hashTable[hash] = append(hashTable[hash], i)
				mu.Unlock()
			}
		}(w)
	}
	wg.Wait()

	return time.Since(startTime).Seconds()
}

/*********************************************************
*     CASE 2: Sequential Baseline (hash-workers = 1)     *
*********************************************************/
func runSequential(bstDatasets [][]int, startTime time.Time) (map[int][]int, map[int]*Node, float64, float64) {
	hashTable := make(map[int][]int)
	treeRoots := make(map[int]*Node)

	for id, values := range bstDatasets {
		var root *Node
		for _, val := range values {
			root = Insert(root, val)
		}
		treeRoots[id] = root
		hash := generateHash(root)
		hashTable[hash] = append(hashTable[hash], id)
	}

	elapsed := time.Since(startTime).Seconds()
	return hashTable, treeRoots, elapsed, elapsed
}

/*******************************************************************
*    CASE 3: Channel Manager Implementation (-data-workers = 1)    *
*******************************************************************/
func runChannelManager(cfg Config, bstDatasets [][]int, startTime time.Time) (map[int][]int, map[int]*Node, float64, float64) {
	hashTable := make(map[int][]int)
	treeRoots := make(map[int]*Node)

	resultsChan := make(chan HashResult, len(bstDatasets))
	var wg sync.WaitGroup
	var managerWg sync.WaitGroup

	// Central manager goroutine updates maps safely from the channel
	managerWg.Add(1)
	go func() {
		defer managerWg.Done()
		for res := range resultsChan {
			treeRoots[res.id] = res.root
			hashTable[res.hash] = append(hashTable[res.hash], res.id)
		}
	}()

	// Launch hash workers
	for w := 0; w < cfg.hashWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := workerID; i < len(bstDatasets); i += cfg.hashWorkers {
				values := bstDatasets[i]
				var root *Node
				for _, val := range values {
					root = Insert(root, val)
				}
				hash := generateHash(root)
				resultsChan <- HashResult{id: i, hash: hash, root: root}
			}
		}(w)
	}

	wg.Wait()
	hashTime := time.Since(startTime).Seconds()

	close(resultsChan)
	managerWg.Wait()
	groupTime := time.Since(startTime).Seconds()
	return hashTable, treeRoots, hashTime, groupTime
}

/*************************************************************************
*   CASE 4: Mutex Lock Implementation (-data-workers = i, where i > 1)   *
*************************************************************************/
func runMutexWorkers(cfg Config, bstDatasets [][]int, startTime time.Time) (map[int][]int, map[int]*Node, float64, float64) {
	hashTable := make(map[int][]int)
	treeRoots := make(map[int]*Node)

	var wg sync.WaitGroup
	var mu sync.Mutex

	for w := 0; w < cfg.hashWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for i := workerID; i < len(bstDatasets); i += cfg.hashWorkers {
				values := bstDatasets[i]
				var root *Node
				for _, val := range values {
					root = Insert(root, val)
				}
				hash := generateHash(root)

				mu.Lock()
				treeRoots[i] = root
				hashTable[hash] = append(hashTable[hash], i)
				mu.Unlock()
			}
		}(w)
	}
	wg.Wait()

	elapsed := time.Since(startTime).Seconds()
	return hashTable, treeRoots, elapsed, elapsed
}

/*************************************************************************************************
*     CASE 5: Fine-Grained Synchronization (-hash-workers=i -data-workers=j where i > j > 1)     *
*************************************************************************************************/
func runFineGrainedWorkers(cfg Config, bstDatasets [][]int, startTime time.Time) (map[int][]int, map[int]*Node, float64, float64) {
	hashTable := make(map[int][]int)
	treeRoots := make(map[int]*Node)

	j := cfg.dataWorkers
	dataChannels := make([]chan HashResult, j)
	for k := 0; k < j; k++ {
		dataChannels[k] = make(chan HashResult, len(bstDatasets)/j+10)
	}

	var wgHash sync.WaitGroup
	var wgData sync.WaitGroup

	localHashTables := make([]map[int][]int, j)
	localTreeRoots := make([]map[int]*Node, j)

	for k := 0; k < j; k++ {
		localHashTables[k] = make(map[int][]int)
		localTreeRoots[k] = make(map[int]*Node)

		wgData.Add(1)
		go func(workerIndex int, ch chan HashResult) {
			defer wgData.Done()
			for res := range ch {
				localHashTables[workerIndex][res.hash] = append(localHashTables[workerIndex][res.hash], res.id)
				localTreeRoots[workerIndex][res.id] = res.root
			}
		}(k, dataChannels[k])
	}

	// Launch hash workers
	for w := 0; w < cfg.hashWorkers; w++ {
		wgHash.Add(1)
		go func(workerID int) {
			defer wgHash.Done()
			for i := workerID; i < len(bstDatasets); i += cfg.hashWorkers {
				values := bstDatasets[i]
				var root *Node
				for _, val := range values {
					root = Insert(root, val)
				}
				hash := generateHash(root)

				targetChannel := hash % j
				dataChannels[targetChannel] <- HashResult{id: i, hash: hash, root: root}
			}
		}(w)
	}

	wgHash.Wait()
	hashTime := time.Since(startTime).Seconds()

	for k := 0; k < j; k++ {
		close(dataChannels[k])
	}
	wgData.Wait()

	// Merge local results into master tables
	for k := 0; k < j; k++ {
		for id, root := range localTreeRoots[k] {
			treeRoots[id] = root
		}
		for hash, ids := range localHashTables[k] {
			hashTable[hash] = append(hashTable[hash], ids...)
		}
	}

	groupTime := time.Since(startTime).Seconds()
	return hashTable, treeRoots, hashTime, groupTime
}



// Helper function to print hash groups
func printHashGroups(hashTable map[int][]int) {
	for hash, ids := range hashTable {
		if len(ids) > 1 {
			fmt.Printf("%d:", hash)
			for _, id := range ids {
				fmt.Printf(" %d", id)
			}
			fmt.Println()
		}
	}
}