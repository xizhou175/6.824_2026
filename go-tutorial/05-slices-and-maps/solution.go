//go:build ignore

package main

import (
	"fmt"
	"sort"
	"strings"
)

func main() {
	text := `the quick brown fox jumps over the lazy dog
the dog barked at the fox and the fox ran away
the quick fox was too quick for the lazy dog`

	// Step 1: Split into words
	words := strings.Fields(text)

	// Step 2: Count frequencies
	freq := map[string]int{}
	for _, word := range words {
		freq[word]++
	}

	// Step 3: Get unique words and sort by frequency
	unique := make([]string, 0, len(freq))
	for word := range freq {
		unique = append(unique, word)
	}
	sort.Slice(unique, func(i, j int) bool {
		return freq[unique[i]] > freq[unique[j]]
	})

	// Print top 5
	fmt.Println("Top 5 words:")
	for i := 0; i < 5 && i < len(unique); i++ {
		fmt.Printf("  %q appeared %d times\n", unique[i], freq[unique[i]])
	}
}
