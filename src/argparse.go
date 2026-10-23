package main

import (
    "flag"
    "fmt"
)

type Config struct {
    hashWorkers int
    dataWorkers int
    compWorkers int
    inputFile   string
}

func argparse() (Config, bool) {

    hashPtr := flag.Int("hash-workers", 0, "number of hash workers")
    dataPtr := flag.Int("data-workers", 0, "number of data workers")
    compPtr := flag.Int("comp-workers", 0, "number of comparison workers")

    inputPtr := flag.String("input", "", "input file path")
    flag.Parse()

    if  *hashPtr == 0 || *inputPtr == "" {
        fmt.Println("Usage:")
        fmt.Println("-hash-workers=<number of hash workers to hash BSTs> <optional>")
        fmt.Println("-data-workers=<number of workers to update the map> <optional>")
        fmt.Println("-comp-workers=<number of workers to do the comparisons> <required>")
        fmt.Println("-input=<file_name> <requried>")
        return Config{}, false
    }


    cfg := Config {
		hashWorkers: *hashPtr,
		dataWorkers: *dataPtr,
		compWorkers: *compPtr,
		inputFile:   *inputPtr,
	}

    return cfg, true
}