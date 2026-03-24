# 07: File I/O & JSON

## The Idea

Programs need to read and write files. In MapReduce (Lab 1), workers read input files,
write intermediate key-value pairs as JSON, and produce output files.

## Reading Files

```go
// Read entire file into memory
data, err := os.ReadFile("input.txt")
if err != nil {
    log.Fatal(err)
}
text := string(data)
```

## Writing Files

```go
// Create and write to a file
file, err := os.Create("output.txt")
if err != nil {
    log.Fatal(err)
}
defer file.Close()

fmt.Fprintf(file, "Hello, %s!\n", "world")
```

## Atomic File Writes (Important for Lab 1!)

If your program crashes mid-write, you get a corrupt file. The fix:
write to a temp file, then rename it (rename is atomic on most systems).

```go
// 1. Write to temporary file
tmpFile, _ := os.CreateTemp("", "output-*.txt")
fmt.Fprintf(tmpFile, "important data")
tmpFile.Close()

// 2. Atomic rename — either the old file or new file exists, never a half-written one
os.Rename(tmpFile.Name(), "output.txt")
```

## JSON Encoding/Decoding

MapReduce intermediate files use JSON format.

```go
// Writing JSON
type KeyValue struct {
    Key   string
    Value string
}

file, _ := os.Create("intermediate.json")
enc := json.NewEncoder(file)
enc.Encode(KeyValue{"apple", "1"})
enc.Encode(KeyValue{"banana", "1"})
file.Close()

// Reading JSON
file, _ = os.Open("intermediate.json")
dec := json.NewDecoder(file)
for {
    var kv KeyValue
    if err := dec.Decode(&kv); err != nil {
        break  // end of file
    }
    fmt.Println(kv.Key, kv.Value)
}
```

## Exercise

Open `main.go` — read a CSV file, transform the data, and write it as JSON.
