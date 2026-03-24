//go:build ignore

package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

type GameState struct {
	PlayerName string
	Level      int
	Score      int
	Inventory  []string
	Position   Position
}

type Position struct {
	X float64
	Y float64
}

func SaveGame(state GameState) []byte {
	var buf bytes.Buffer
	enc := gob.NewEncoder(&buf)
	enc.Encode(state)
	return buf.Bytes()
}

func LoadGame(data []byte) GameState {
	r := bytes.NewBuffer(data)
	dec := gob.NewDecoder(r)
	var state GameState
	dec.Decode(&state)
	return state
}

func main() {
	original := GameState{
		PlayerName: "Hero",
		Level:      5,
		Score:      1250,
		Inventory:  []string{"sword", "shield", "potion"},
		Position:   Position{X: 10.5, Y: -3.2},
	}
	fmt.Println("Original:", original)

	data := SaveGame(original)
	fmt.Printf("Saved to %d bytes\n", len(data))

	loaded := LoadGame(data)
	fmt.Println("Loaded: ", loaded)

	if loaded.PlayerName == original.PlayerName &&
		loaded.Level == original.Level &&
		loaded.Score == original.Score &&
		len(loaded.Inventory) == len(original.Inventory) {
		fmt.Println("\nSUCCESS! State survived the save/load cycle.")
	} else {
		fmt.Println("\nBUG! Loaded state doesn't match original.")
	}
}
