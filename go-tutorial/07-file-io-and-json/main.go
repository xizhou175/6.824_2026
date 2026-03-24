package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// === EXERCISE: CSV to JSON Converter ===
//
// Read input.csv, parse it, and write output.json.
// Uses the same patterns as MapReduce Lab 1.

// Person represents one row of our CSV
type Person struct {
	Name string `json:"name"`
	Age  int    `json:"age"`
	City string `json:"city"`
}

func main() {
	// TODO 1: Read the file "input.csv" into a string.
	// Use os.ReadFile("input.csv")
	// It returns ([]byte, error). Convert []byte to string with string(data).
	// If there's an error, print it and return.

	// TODO 2: Parse the CSV data.
	// a. Split the string into lines: strings.Split(text, "\n")
	// b. Skip the first line (it's the header: "name,age,city")
	// c. For each remaining non-empty line:
	//    - Split by comma: strings.Split(line, ",")
	//    - Convert age string to int: strconv.Atoi(fields[1])
	//    - Create a Person struct and append it to a []Person slice

	// TODO 3: Write the []Person slice to "output.json" using atomic write.
	// Steps:
	//   a. Create a temp file: os.CreateTemp("", "output-*.json")
	//   b. Create a JSON encoder: json.NewEncoder(tmpFile)
	//   c. Use encoder.SetIndent("", "  ") for pretty printing
	//   d. Encode the entire slice: encoder.Encode(people)
	//   e. Close the temp file
	//   f. Rename to "output.json": os.Rename(tmpFile.Name(), "output.json")

	// TODO 4: Read back output.json and print it to verify.
	// Use os.ReadFile("output.json") and print the content.

	// Suppress unused import warnings — delete these when you use the imports
	_ = json.NewEncoder
	_ = os.ReadFile
	_ = strconv.Atoi
	_ = strings.Split

	fmt.Println("Complete the TODOs! Run with: go run main.go")
}
