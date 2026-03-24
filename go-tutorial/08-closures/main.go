package main

import (
	"fmt"
	"sync"
	"time"
)

// === EXERCISE: Parallel Task Runner ===
//
// Build a function that takes a list of tasks (functions) and runs them
// all in parallel, collecting their results.

// Task is a function that takes no arguments and returns a string.
type Task func() string

// TODO 1: Implement RunAll — runs all tasks in parallel and returns their results.
//
// func RunAll(tasks []Task) []string {
//     results := make([]string, len(tasks))
//     var wg sync.WaitGroup
//
//     for i, task := range tasks {
//         wg.Add(1)
//         // IMPORTANT: Pass both i and task as parameters to avoid the closure bug!
//         go func(index int, t Task) {
//             defer wg.Done()
//             results[index] = t()  // run the task and store result at correct index
//         }(i, task)
//     }
//
//     wg.Wait()
//     return results
// }

func main() {
	// Create some tasks using closures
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

	// TODO 2: Uncomment this after implementing RunAll:
	//
	// start := time.Now()
	// results := RunAll(tasks)
	// elapsed := time.Since(start)
	//
	// for i, r := range results {
	//     fmt.Printf("Result %d: %s\n", i, r)
	// }
	// fmt.Printf("All tasks completed in %v (should be ~200ms, not ~450ms)\n", elapsed)

	// === BONUS: Demonstrate the loop closure bug ===
	// TODO 3: Uncomment and run this to see the bug, then fix it.
	//
	// fmt.Println("\n=== Closure Bug Demo ===")
	// names := []string{"Alice", "Bob", "Charlie", "Diana", "Eve"}
	// var wg sync.WaitGroup
	// for _, name := range names {
	//     wg.Add(1)
	//     go func() {              // BUG: captures 'name' variable
	//         defer wg.Done()
	//         fmt.Println("Hello,", name)
	//     }()
	// }
	// wg.Wait()
	// fmt.Println("(All probably printed the same name — that's the bug!)")
	//
	// FIX: Change to go func(n string) { ... }(name)

	_ = sync.WaitGroup{}
	_ = time.Now()
	_ = tasks

	fmt.Println("Complete the TODOs!")
}
