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

	fmt.Println(bstDatasets)

}