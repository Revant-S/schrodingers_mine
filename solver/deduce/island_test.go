package deduce

import (
	"Schrodingers_Mine/protocol"
	"testing"
)

func TestGetIsLands_Perimeter_NoDeps(t *testing.T) {
	board := [][]int{
		{1, 1, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, 1},
		{protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered},
		{1, 2, protocol.Covered, protocol.Covered, 2, protocol.Covered, protocol.Covered, protocol.Covered, protocol.Covered},
		{0, 1, 1, 2, protocol.Covered, 2, 1, 2, protocol.Covered},
		{0, 0, 0, 1, 1, 1, 0, 1, protocol.Covered},
		{0, 0, 0, 0, 0, 1, 1, 2, 1},
		{0, 0, 0, 0, protocol.Covered, 2, protocol.Covered, 2, 0},
		{0, 0, 0, 0, 1, 3, protocol.Covered, 2, 0},
		{0, 0, 0, 0, 1, protocol.Covered, protocol.Covered, 1, 0},
	}

	expectedIslands := [][]square{
		{
			{row: 6, col: 5}, {row: 7, col: 5}, {row: 7, col: 4}, {row: 8, col: 4},
		},
		{
			{row: 6, col: 7}, {row: 7, col: 7}, {row: 8, col: 7},
		},
	}

	// Correct initialization
	d := &Deduce{}
	d.NewGame(len(board), len(board[0]), 10)

	resultIslands := d.getIsLands(board)

	if len(resultIslands) != len(expectedIslands) {
		t.Fatalf("Expected %d islands, but got %d", len(expectedIslands), len(resultIslands))
	}

	serializeIsland := func(island []square) map[square]int {
		m := make(map[square]int)
		for _, sq := range island {
			m[sq]++
		}
		return m
	}

	mapsEqual := func(m1, m2 map[square]int) bool {
		if len(m1) != len(m2) {
			return false
		}
		for k, v := range m1 {
			if m2[k] != v {
				return false
			}
		}
		return true
	}

	for _, expIsland := range expectedIslands {
		expMap := serializeIsland(expIsland)
		found := false

		for _, resIsland := range resultIslands {
			resMap := serializeIsland(resIsland)
			if mapsEqual(expMap, resMap) {
				found = true
				break
			}
		}

		if !found {
			t.Errorf("Could not find expected island matching squares: %v", expIsland)
		}
	}
}
