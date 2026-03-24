package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
)

// === EXERCISE: Save & Load Game State ===
//
// Simulate Raft's persist/restore pattern by saving and loading game state.

// GameState represents a saved game.
// ALL fields must be Capitalized for gob to see them!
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

// TODO 1: Implement SaveGame.
// Encode the GameState into bytes using gob.
//
// func SaveGame(state GameState) []byte {
//     var buf bytes.Buffer
//     enc := gob.NewEncoder(&buf)
//     enc.Encode(state)
//     return buf.Bytes()
// }

// TODO 2: Implement LoadGame.
// Decode bytes back into a GameState using gob.
//
// func LoadGame(data []byte) GameState {
//     r := bytes.NewBuffer(data)
//     dec := gob.NewDecoder(r)
//     var state GameState
//     dec.Decode(&state)    // note: pass a POINTER
//     return state
// }

func main() {
	// Create a game state
	original := GameState{
		PlayerName: "Hero",
		Level:      5,
		Score:      1250,
		Inventory:  []string{"sword", "shield", "potion"},
		Position:   Position{X: 10.5, Y: -3.2},
	}
	fmt.Println("Original:", original)

	// Uncomment after implementing SaveGame and LoadGame:

	// // Save it
	// data := SaveGame(original)
	// fmt.Printf("Saved to %d bytes\n", len(data))
	//
	// // Load it back
	// loaded := LoadGame(data)
	// fmt.Println("Loaded: ", loaded)
	//
	// // Verify they match
	// if loaded.PlayerName == original.PlayerName &&
	//     loaded.Level == original.Level &&
	//     loaded.Score == original.Score &&
	//     len(loaded.Inventory) == len(original.Inventory) {
	//     fmt.Println("\nSUCCESS! State survived the save/load cycle.")
	// } else {
	//     fmt.Println("\nBUG! Loaded state doesn't match original.")
	// }

	_ = bytes.Buffer{}
	_ = gob.NewEncoder
	fmt.Println("\nComplete the TODOs!")
}
