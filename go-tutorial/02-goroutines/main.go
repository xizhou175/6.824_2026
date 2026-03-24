package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// === EXERCISE: Parallel File Downloader (Simulated) ===
//
// Simulate downloading 5 files in parallel. Each "download" just sleeps
// for a random time (100-500ms). Print when each starts and finishes.
//
// Without goroutines: ~1.5 seconds total (sequential)
// With goroutines: ~0.5 seconds total (parallel)

// simulateDownload pretends to download a file.
// It sleeps for a random duration to simulate network delay.
func simulateDownload(filename string) {
	ms := 100 + rand.Intn(400) // random 100-500ms
	fmt.Printf("  Starting download: %s (%dms)\n", filename, ms)
	time.Sleep(time.Duration(ms) * time.Millisecond)
	fmt.Printf("  Finished download: %s\n", filename)
}

func main() {
	files := []string{"report.pdf", "photo.jpg", "data.csv", "video.mp4", "notes.txt"}

	// --- Part 1: Sequential (slow) ---
	fmt.Println("=== Sequential Downloads ===")
	start := time.Now()
	for _, f := range files {
		simulateDownload(f)
	}
	fmt.Printf("Sequential took: %v\n\n", time.Since(start))

	// --- Part 2: Parallel (fast) ---
	// TODO: Download all files in parallel using goroutines.
	// Use a sync.WaitGroup to wait for all downloads to complete.
	//
	// Steps:
	//   1. Create a sync.WaitGroup
	//   2. Loop through files
	//   3. For each file: call wg.Add(1), then launch a goroutine
	//   4. Inside the goroutine: call defer wg.Done(), then simulateDownload
	//   5. After the loop: call wg.Wait()
	//
	// IMPORTANT: Pass the filename to the goroutine as a parameter!
	//   go func(f string) { ... }(filename)  // correct
	//   go func() { use filename }()          // BUG — see exercise 08

	fmt.Println("=== Parallel Downloads ===")
	start = time.Now()

	// YOUR CODE HERE
	_ = sync.WaitGroup{} // delete this line and write your solution

	fmt.Printf("Parallel took: %v\n", time.Since(start))
	fmt.Println("\nParallel should be much faster than sequential!")
}
