package handlers

import (
	"bufio"
	"fmt"
	"os"
)

// ReadAndValidate opens the input file, scans it line-by-line, and extracts
// 4x4 text blocks. It validates line lengths and spacing requirements,
// parses each block into a Tetromino, and assigns sequential IDs ('A', 'B', etc.).
func ReadAndValidate(filename string) ([]Tetromino, error) {
	// Slice to temporarily store the 4 string rows of the current tetromino block
	var currentBlock []string

	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close() // Ensure the file descriptor is released when the function exits

	scanner := bufio.NewScanner(file)
	var alltetrominos []Tetromino
	lineCount := 0

	// Loop through the file line by line
	for scanner.Scan() {
		line := scanner.Text()

		// Every 5th line (indices 4, 9, 14, etc.) acts as a separator and MUST be completely empty
		if (lineCount+1)%5 == 0 {
			if line != "" {
				return nil, fmt.Errorf("invalid format: expected an empty line separator at line %d", lineCount+1)
			}
		} else {
			// Validate block rows: they cannot be empty and must have an exact length of 4 characters
			if line == "" || len(line) != 4 {
				return nil, fmt.Errorf("invalid line length or unexpected empty line at line %d", lineCount+1)
			}

			// Accumulate the current row into our temporary block buffer
			currentBlock = append(currentBlock, line)

			// Once we have collected a full set of 4 rows, process the block
			if len(currentBlock) == 4 {
				// Parse strings into coordinate structures and normalize them
				block, err := ParseBlock(currentBlock)
				if err != nil {
					// Return nil because the format is false
					return nil, fmt.Errorf("invalid format tetromino starting near line %d", lineCount-2)
				}
				alltetrominos = append(alltetrominos, block)

				// Assign a sequential uppercase letter ID ('A' = 65, 'B' = 66, etc.)
				alltetrominos[len(alltetrominos)-1].ID = rune((len(alltetrominos) - 1) + 65)

				// Reset the temporary block buffer for the next tetromino piece
				currentBlock = nil
			}
		}
		lineCount++
	}

	// Check if the scanner encountered any read errors mid-file
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	// Validation: If the file ended but we still have remaining lines in our buffer,
	// it means the last tetromino block was cut short (incomplete 4x4 matrix).
	if len(currentBlock) > 0 {
		return nil, fmt.Errorf("invalid format: incomplete tetromino block at the end of the file")
	}

	return alltetrominos, nil
}
