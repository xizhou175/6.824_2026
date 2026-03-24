package main

import (
	"fmt"
	"sync"
	"testing"
)

// Run with: go test -race -v

func TestBasicOperations(t *testing.T) {
	kv := NewKVStore()

	// Put and Get
	kv.Put("hello", "world")
	val, ok := kv.Get("hello")
	if !ok || val != "world" {
		t.Errorf("Get('hello') = %q, %v; want 'world', true", val, ok)
	}

	// Get non-existent
	_, ok = kv.Get("missing")
	if ok {
		t.Error("Get('missing') should return false")
	}

	// Overwrite
	kv.Put("hello", "go")
	val, _ = kv.Get("hello")
	if val != "go" {
		t.Errorf("After overwrite, Get('hello') = %q; want 'go'", val)
	}
}

func TestDelete(t *testing.T) {
	kv := NewKVStore()
	kv.Put("a", "1")
	kv.Put("b", "2")

	existed := kv.Delete("a")
	if !existed {
		t.Error("Delete('a') should return true")
	}

	_, ok := kv.Get("a")
	if ok {
		t.Error("After delete, Get('a') should return false")
	}

	existed = kv.Delete("nonexistent")
	if existed {
		t.Error("Delete('nonexistent') should return false")
	}

	if kv.Len() != 1 {
		t.Errorf("Len() = %d; want 1", kv.Len())
	}
}

func TestKeys(t *testing.T) {
	kv := NewKVStore()
	kv.Put("c", "3")
	kv.Put("a", "1")
	kv.Put("b", "2")

	keys := kv.Keys()
	if len(keys) != 3 {
		t.Fatalf("Keys() returned %d keys; want 3", len(keys))
	}
	// Keys should be sorted
	if keys[0] != "a" || keys[1] != "b" || keys[2] != "c" {
		t.Errorf("Keys() = %v; want [a b c]", keys)
	}
}

func TestSaveLoad(t *testing.T) {
	kv := NewKVStore()
	kv.Put("x", "10")
	kv.Put("y", "20")
	kv.Put("z", "30")

	data := kv.Save()
	if len(data) == 0 {
		t.Fatal("Save() returned empty data")
	}

	kv2 := NewKVStore()
	kv2.Load(data)

	for _, key := range []string{"x", "y", "z"} {
		v1, _ := kv.Get(key)
		v2, ok := kv2.Get(key)
		if !ok || v1 != v2 {
			t.Errorf("After Load, Get(%q) = %q; want %q", key, v2, v1)
		}
	}
}

func TestConcurrent(t *testing.T) {
	kv := NewKVStore()
	var wg sync.WaitGroup

	// 100 goroutines each doing 100 operations
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", id)
			value := fmt.Sprintf("value-%d", id)

			kv.Put(key, value)

			got, ok := kv.Get(key)
			if !ok {
				t.Errorf("goroutine %d: Get(%q) not found", id, key)
			}
			if got != value {
				t.Errorf("goroutine %d: Get(%q) = %q; want %q", id, key, got, value)
			}
		}(i)
	}
	wg.Wait()

	if kv.Len() != 100 {
		t.Errorf("After concurrent puts, Len() = %d; want 100", kv.Len())
	}
}

func TestConcurrentReadWrite(t *testing.T) {
	kv := NewKVStore()
	kv.Put("shared", "initial")

	var wg sync.WaitGroup

	// Writers
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			kv.Put("shared", fmt.Sprintf("value-%d", id))
		}(i)
	}

	// Readers
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			kv.Get("shared")   // should not panic or race
			kv.Keys()          // should not panic or race
			kv.Len()           // should not panic or race
		}()
	}

	wg.Wait()

	// shared should have some value (we don't know which writer won)
	_, ok := kv.Get("shared")
	if !ok {
		t.Error("'shared' key should exist")
	}
}
