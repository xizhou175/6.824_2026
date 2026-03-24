//go:build ignore

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	City string `json:"city"`
}

func main() {
	// Step 1: Read the CSV file
	data, err := os.ReadFile("input.csv")
	if err != nil {
		log.Fatal("Error reading file:", err)
	}
	text := string(data)

	// Step 2: Parse CSV into structs
	lines := strings.Split(strings.TrimSpace(text), "\n")
	var people []Person

	for _, line := range lines[1:] { // skip header
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ",")
		age, _ := strconv.Atoi(fields[1])
		people = append(people, Person{
			Name: fields[0],
			Age:  age,
			City: fields[2],
		})
	}

	fmt.Printf("Parsed %d people from CSV\n", len(people))

	// Step 3: Atomic write to JSON
	tmpFile, err := os.CreateTemp("", "output-*.json")
	if err != nil {
		log.Fatal("Error creating temp file:", err)
	}

	encoder := json.NewEncoder(tmpFile)
	encoder.SetIndent("", "  ")
	encoder.Encode(people)
	tmpFile.Close()

	os.Rename(tmpFile.Name(), "output.json")
	fmt.Println("Wrote output.json (atomic write)")

	// Step 4: Read back and verify
	result, _ := os.ReadFile("output.json")
	fmt.Println("\nContents of output.json:")
	fmt.Println(string(result))
}
