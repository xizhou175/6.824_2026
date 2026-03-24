package main

import (
	"sync"
	"testing"
)

// Run with: go test -race
// This test launches many goroutines to stress-test your Counter.

func TestCounterConcurrent(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup

	n := 10000
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Increment()
		}()
	}
	wg.Wait()

	if c.Get() != n {
		t.Errorf("expected %d, got %d", n, c.Get())
	}
}

func TestCounterMultipleRounds(t *testing.T) {
	c := &Counter{}
	var wg sync.WaitGroup

	// Run 5 rounds of 1000 increments each
	for round := 0; round < 5; round++ {
		for i := 0; i < 1000; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				c.Increment()
			}()
		}
	}
	wg.Wait()

	if c.Get() != 5000 {
		t.Errorf("expected 5000, got %d", c.Get())
	}
}
