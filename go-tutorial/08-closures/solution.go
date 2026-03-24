//go:build ignore

package main

import (
	"fmt"
	"sync"
	"time"
)

type Task func() string

func RunAll(tasks []Task) []string {
	results := make([]string, len(tasks))
	var wg sync.WaitGroup

	for i, task := range tasks {
		wg.Add(1)
		go func(index int, t Task) {
			defer wg.Done()
			results[index] = t()
		}(i, task)
	}

	wg.Wait()
	return results
}

func main() {
	tasks := []Task{
		func() string {
			time.Sleep(100 * time.Millisecond)
			return "Task A done"
		},
		func() string {
			time.Sleep(200 * time.Millisecond)
			return "Task B done"
		},
		func() string {
			time.Sleep(150 * time.Millisecond)
			return "Task C done"
		},
	}

	start := time.Now()
	results := RunAll(tasks)
	elapsed := time.Since(start)

	for i, r := range results {
		fmt.Printf("Result %d: %s\n", i, r)
	}
	fmt.Printf("All tasks completed in %v (should be ~200ms, not ~450ms)\n", elapsed)

	// Fixed closure demo
	fmt.Println("\n=== Fixed Closure Demo ===")
	names := []string{"Alice", "Bob", "Charlie", "Diana", "Eve"}
	var wg sync.WaitGroup
	for _, name := range names {
		wg.Add(1)
		go func(n string) {
			defer wg.Done()
			fmt.Println("Hello,", n)
		}(name)
	}
	wg.Wait()
}
