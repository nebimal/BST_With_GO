package main

import (
	"io/ioutil"
	"log"
	"strconv"
	"strings"
)

func readInputFile(filePath string) ([][]int) {
	content, err := ioutil.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	var bstList [][] int

	// Content is the entire file, split it up into lines.
	lines := strings.Split(string(content), "\n")

	for _, line := range lines {
		// Removes the newline character \n
		line = strings.TrimSpace(line)

		// Skip empty lines
		if line == "" {
			continue
		}

		// Split the numbers separated by a space.
		fields := strings.Fields(line)
		var numbers []int

		// Convert string to an int
		for _, field := range fields {
			num, err := strconv.Atoi(field)
			if err != nil {
				log.Fatal(err)
			}
			numbers = append(numbers, num)
		}

		bstList = append(bstList, numbers)

	}

	return bstList

}