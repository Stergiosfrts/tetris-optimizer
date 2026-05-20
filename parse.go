package main

import (
	"fmt"
)

func ParseBlock(block []string) (Tetromino, error) {
	var t Tetromino
	count := 0
	for y, line := range block {
		for x, ind := range line {
			if ind == '#' {
				t.Points[count] = Point{X: x, Y: y}
				count++
			}
		}
	}
	if count != 4 {
		return t, fmt.Errorf("invalid piece")
	}
	if IsConnected(t.Points) {
		return t, nil
	}

	return ShiftToZero(t), fmt.Errorf("invalid piece")
}

func IsConnected(t [4]Point) bool {
	connections := 0
	for i := 0; i < 4; i++ {
		for j := i + 1; j < 4; j++ {
			if t[i].X == t[j].X {
				def := t[i].Y - t[j].Y
				if abs(def) == 1 {
					connections++
				}
			}
			if t[i].Y == t[j].Y {
				def := t[i].X - t[j].X
				if abs(def) == 1 {
					connections++
				}
			}
		}
	}
	if connections >= 3 {
		return true
	} else {
		return false
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
