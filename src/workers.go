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
func RunPipeline(cfg Config, bstDatasets [][]int) {
	treeRoots := make(map[int]*Node)
	hashTable := make(map[int][]int)

	startTime := time.Now()

	/*************************************************************
	*       CASE 1: Sequential Baseline (hash-workers = 1)       *
	*************************************************************/
	if cfg.hashWorkers == 1 {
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
		if cfg.dataWorkers == 0 {
			fmt.Printf("hashTime: %.6f\n", elapsed)
		} else {
			fmt.Printf("hashGroupTime: %.6f\n", elapsed)
			printHashGroups(hashTable)
		}
		return
	}

	/*******************************************************************
	*    CASE 2: Channel Manager Implementation (-data-workers = 1)    *
	*******************************************************************/
	if cfg.dataWorkers == 1 {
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

					// Send result to the channel
					resultsChan <- HashResult{id: i, hash: hash, root: root}
				}
			}(w)
		}

		wg.Wait()
		close(resultsChan)
		managerWg.Wait() // Wait for manager to finish processing channel

		elapsed := time.Since(startTime).Seconds()
		fmt.Printf("hashGroupTime: %.6f\n", elapsed)
		printHashGroups(hashTable)
		return
	}

	/*************************************************************************
	*   CASE 3: Mutex Lock Implementation (-data-workers = i, where i > 1)   *
	*************************************************************************/
	if cfg.dataWorkers > 1 && cfg.dataWorkers == cfg.hashWorkers {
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

					// Safely update shared data structures using Mutex lock
					mu.Lock()
					treeRoots[i] = root
					hashTable[hash] = append(hashTable[hash], i)
					mu.Unlock()
				}
			}(w)
		}
		wg.Wait()

		elapsed := time.Since(startTime).Seconds()
		if cfg.dataWorkers == 0 {
			fmt.Printf("hashTime: %.6f\n", elapsed)
		} else {
			fmt.Printf("hashGroupTime: %.6f\n", elapsed)
			printHashGroups(hashTable)
		}
		return
	}

 	/*************************************************************************************************
	*     CASE 4: Fine-Grained Synchronization (-hash-workers=i -data-workers=j where i > j > 1)     *
	*************************************************************************************************/
	if cfg.hashWorkers > cfg.dataWorkers && cfg.dataWorkers > 1 {
		j := cfg.dataWorkers
		dataChannels := make([]chan HashResult, j)
		for k := 0; k < j; k++ {
			dataChannels[k] = make(chan HashResult, len(bstDatasets)/j+10)
		}

		var wgHash sync.WaitGroup
		var wgData sync.WaitGroup

		// Each data worker maintains its own local storage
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

					// Route deterministically by hash to ensure a hash is handled only by one data worker
					targetChannel := hash % j
					dataChannels[targetChannel] <- HashResult{id: i, hash: hash, root: root}
				}
			}(w)
		}

		wgHash.Wait()
		for k := 0; k < j; k++ {
			close(dataChannels[k])
		}
		wgData.Wait()

		// Merge local worker results into master tables
		for k := 0; k < j; k++ {
			for id, root := range localTreeRoots[k] {
				treeRoots[id] = root
			}
			for hash, ids := range localHashTables[k] {
				hashTable[hash] = append(hashTable[hash], ids...)
			}
		}

		elapsed := time.Since(startTime).Seconds()
		fmt.Printf("hashGroupTime: %.6f\n", elapsed)
		printHashGroups(hashTable)
		return
	}

	/************************************************************
	*     CASE 5: Hash-Only Measurement (-data-workers = 0)     *
	************************************************************/
	if cfg.dataWorkers == 0 {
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
		fmt.Printf("hashTime: %.6f\n", elapsed)
	}
}

// Helper function to print hash groups
func printHashGroups(hashTable map[int][]int) {
	for hash, ids := range hashTable {
		if len(ids) > 1 {
			fmt.Printf("hash%d:", hash)
			for _, id := range ids {
				fmt.Printf(" %d", id)
			}
			fmt.Println()
		}
	}
}