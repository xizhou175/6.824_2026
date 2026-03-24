//go:build ignore

package main

import (
	"fmt"
	"sync"
)

type Counter struct {
	mu    sync.Mutex
	value int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.value++
}

func (c *Counter) Get() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.value
}

func main() {
	c := &Counter{}
	var wg sync.WaitGroup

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
