package main

import (
	"fmt"
	"sync"
)

// === EXERCISE: Fix the Race Condition ===
//
// This program has a bug: multiple goroutines modify shared data without a lock.
// Your job: add a sync.Mutex to make it thread-safe.
//
// Run with: go run -race main.go
// The race detector should report NO races when you're done.

// Counter is shared between goroutines. It's currently BROKEN.
// TODO 1: Add a sync.Mutex field to this struct (call it "mu")
type Counter struct {
	value int
}

// Increment adds 1 to the counter.
// TODO 2: Add locking so only one goroutine can change value at a time.
// Use the pattern: c.mu.Lock() / defer c.mu.Unlock()
func (c *Counter) Increment() {
	c.value++
}

// Get returns the current value.
// TODO 3: Add locking here too — reading shared data also needs a lock!
func (c *Counter) Get() int {
	return c.value
}

func main() {
	c := &Counter{}
	var wg sync.WaitGroup

	// Launch 1000 goroutines, each incrementing the counter once
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}

	wg.Wait()

	fmt.Printf("Final count: %d (should be 1000)\n", c.Get())

	if c.Get() == 1000 {
		fmt.Println("SUCCESS! No race condition.")
	} else {
		fmt.Println("BUG! Race condition detected — count is wrong.")
	}
}
