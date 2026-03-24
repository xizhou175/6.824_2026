package main

import (
	"fmt"
	"sort"
	"strings"
)

// === EXERCISE: Word Frequency Counter ===
//
// Given a text string, count how many times each word appears,
// then print the top 5 most frequent words.
//
// This is exactly what MapReduce's word count does!

func main() {
	text := `the quick brown fox jumps over the lazy dog
the dog barked at the fox and the fox ran away
the quick fox was too quick for the lazy dog`

	// TODO 1: Split the text into words.
	// Hint: use strings.Fields(text) — it splits on whitespace
	// Store the result in a []string variable called "words"
	_ = strings.Fields // delete this line

	// TODO 2: Count word frequencies using a map.
	// Create a map[string]int called "freq"
	// Loop through words, incrementing freq[word] for each word

	// TODO 3: Find the top 5 words.
	// Strategy:
	//   a. Create a slice of all unique words (loop through the map)
	//   b. Sort the slice by frequency (highest first)
	//      Hint: sort.Slice(words, func(i, j int) bool {
	//          return freq[words[i]] > freq[words[j]]
	//      })
	//   c. Print the first 5 entries
	//
	// Expected output (order may vary for ties):
	//   "the" appeared 7 times
	//   "fox" appeared 4 times
	//   "quick" appeared 3 times
	//   "dog" appeared 3 times
	//   "lazy" appeared 2 times

	_ = sort.Slice // delete this line
	_ = fmt.Println // delete this line

	fmt.Println("Complete the TODOs!")
}
