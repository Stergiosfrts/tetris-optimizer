package handlers

import (
	"fmt"
)

// ParseBlock processes a string slice representing a text grid block,
// extracts the coordinates of '#' characters, validates the piece,
// and normalizes its position to (0,0).
func ParseBlock(block []string) (Tetromino, error) {
	var t Tetromino
	count := 0
	// Scan the grid row by row (y) and column by column (x)
	for y, line := range block {
		for x, ind := range line {
			if ind == '#' {
				// Ensure we don't overflow the 4-point array if input is corrupted
				if count < 4 {
					t.Points[count] = Point{X: x, Y: y}
				}
				count++
			}
		}
	}
	// A valid tetromino must contain exactly 4 blocks
	if count != 4 {
		return t, fmt.Errorf("invalid piece: must have exactly 4 '#' characters")
	}
	// Verify that all 4 blocks are orthogonally connected to each other
	if IsConnected(t.Points) {
		// CRITICAL FIX: Shift to (0,0) only when the piece is VALID and ready to be returned
		return ShiftToZero(t), nil
	}
	// If the blocks are detached, reject the piece as invalid
	return t, fmt.Errorf("invalid piece: blocks are not connected")
}

// IsConnected evaluates whether the 4 points form a contiguous shape.
// It uses a graph-like approach, counting adjacent shared edges.
// Any valid tetromino configuration yields at least 3 total connections.
func IsConnected(t [4]Point) bool {
	connections := 0
	// Compare every unique pair of points to check for adjacency
	for i := 0; i < 4; i++ {
		for j := i + 1; j < 4; j++ {
			// Check vertical adjacency (same X coordinate, Y distance is 1)
			if t[i].X == t[j].X {
				def := t[i].Y - t[j].Y
				if abs(def) == 1 {
					connections++
				}
			}
			// Check horizontal adjacency (same Y coordinate, X distance is 1)
			if t[i].Y == t[j].Y {
				def := t[i].X - t[j].X
				if abs(def) == 1 {
					connections++
				}
			}
		}
	}

	// Standard shapes like I, L, J, Z, S, T require >= 3 connections. O (square) requires 4.
	if connections >= 3 {
		return true
	} else {
		return false
	}
}

// abs is a basic utility function that returns the absolute value of an integer.
// Created locally to avoid type casting over math.Abs (which requires float64).
func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
