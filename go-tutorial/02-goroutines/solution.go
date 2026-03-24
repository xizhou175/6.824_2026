//go:build ignore

package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func simulateDownload(filename string) {
	ms := 100 + rand.Intn(400)
	fmt.Printf("  Starting download: %s (%dms)\n", filename, ms)
	time.Sleep(time.Duration(ms) * time.Millisecond)
	fmt.Printf("  Finished download: %s\n", filename)
}

func main() {
	files := []string{"report.pdf", "photo.jpg", "data.csv", "video.mp4", "notes.txt"}

	fmt.Println("=== Sequential Downloads ===")
	start := time.Now()
	for _, f := range files {
		simulateDownload(f)
	}
	fmt.Printf("Sequential took: %v\n\n", time.Since(start))

	fmt.Println("=== Parallel Downloads ===")
	start = time.Now()

	var wg sync.WaitGroup
	for _, f := range files {
		wg.Add(1)
		go func(filename string) {
			defer wg.Done()
			simulateDownload(filename)
		}(f)
	}
	wg.Wait()

	fmt.Printf("Parallel took: %v\n", time.Since(start))
	fmt.Println("\nParallel should be much faster than sequential!")
}
