package main

import (
	"bufio"
	"fmt"
	"os"
)

func ReadAndValidate(filename string) ([]Tetromino, error) {
	var currentBlock []string
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var alltetrominos []Tetromino
	lineCount := 0

	for scanner.Scan() {
		line := scanner.Text()
		// Every 5th line must be empty to be valid
		if (lineCount+1)%5 == 0 {
			if line != "" {
				return nil, fmt.Errorf("invalid format")
			}
		} else {
			// Οι άλλες γραμμές πρέπει να έχουν μήκος 4
			if len(line) != 4 {
				return nil, fmt.Errorf("invalid line length")
			}
			if line == "" {
				return alltetrominos, fmt.Errorf("invalid format: unexpected empty line inside tetromino block")
			}
			currentBlock = append(currentBlock, line)
			if len(currentBlock) == 4 {
				block, err := ParseBlock(currentBlock)
				if err != nil {
					return alltetrominos, fmt.Errorf("invalid format termino")
				}
				alltetrominos = append(alltetrominos, block)
				alltetrominos[len(alltetrominos)-1].ID = rune((len(alltetrominos) - 1) + 65)
				currentBlock = nil
			}
		}
		lineCount++
	}

	return alltetrominos, nil
}
