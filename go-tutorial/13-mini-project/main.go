package main

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"sync"
)

// === MINI-PROJECT: Concurrent Key-Value Store ===
//
// Build a thread-safe key-value store that supports:
//   - Put(key, value)
//   - Get(key) -> (value, exists)
//   - Delete(key) -> existed
//   - Keys() -> all keys
//   - Save() -> []byte (serialize state)
//   - Load([]byte) (restore state)

// KVStore is a concurrent key-value store.
// TODO 1: Add fields:
//   - mu   sync.Mutex
//   - data map[string]string
type KVStore struct {
	// YOUR FIELDS HERE
}

// NewKVStore creates an initialized KVStore.
// TODO 2: Initialize the map.
func NewKVStore() *KVStore {
	return &KVStore{
		// data: make(map[string]string),
	}
}

// Put stores a key-value pair. Overwrites if key exists.
// TODO 3: Lock, set the value, unlock.
func (kv *KVStore) Put(key, value string) {
	// YOUR CODE HERE
}

// Get retrieves a value by key.
// Returns (value, true) if found, ("", false) if not.
// TODO 4: Lock, read from map, unlock.
func (kv *KVStore) Get(key string) (string, bool) {
	// YOUR CODE HERE
	return "", false
}

// Delete removes a key. Returns true if the key existed.
// TODO 5: Lock, check existence, delete, unlock.
func (kv *KVStore) Delete(key string) bool {
	// YOUR CODE HERE
	return false
}

// Keys returns a sorted slice of all keys.
// TODO 6: Lock, collect keys from map, unlock, sort them.
// Hint: use sort.Strings()
func (kv *KVStore) Keys() []string {
	// YOUR CODE HERE
	return nil
}

// Len returns the number of entries.
func (kv *KVStore) Len() int {
	// YOUR CODE HERE
	return 0
}

// Save serializes the entire store to bytes using gob.
// TODO 7: Lock, encode kv.data with gob, unlock, return bytes.
func (kv *KVStore) Save() []byte {
	// YOUR CODE HERE
	return nil
}

// Load restores the store from bytes.
// TODO 8: Lock, decode bytes into kv.data with gob, unlock.
func (kv *KVStore) Load(data []byte) {
	// YOUR CODE HERE
}

func main() {
	_ = sync.Mutex{}
	_ = bytes.Buffer{}
	_ = gob.NewEncoder

	fmt.Println("=== KV Store Mini-Project ===")
	fmt.Println("Implement the TODOs, then run: go test -race -v")
	fmt.Println("")

	// Quick manual test (uncomment after implementing):

	// kv := NewKVStore()
	// kv.Put("name", "Alice")
	// kv.Put("age", "25")
	// kv.Put("city", "New York")
	//
	// val, ok := kv.Get("name")
	// fmt.Printf("Get 'name': %q (found: %v)\n", val, ok)
	//
	// fmt.Println("Keys:", kv.Keys())
	// fmt.Println("Count:", kv.Len())
	//
	// // Test persistence
	// saved := kv.Save()
	// fmt.Printf("Saved %d bytes\n", len(saved))
	//
	// kv2 := NewKVStore()
	// kv2.Load(saved)
	// val2, _ := kv2.Get("name")
	// fmt.Printf("Loaded store — Get 'name': %q\n", val2)
	//
	// // Test delete
	// existed := kv.Delete("age")
	// fmt.Printf("Delete 'age': existed=%v, remaining keys=%v\n", existed, kv.Keys())
}
