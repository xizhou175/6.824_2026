# 05: Slices & Maps

## The Idea

**Slices** are like Python lists — a growable sequence of items.
**Maps** are like Python dicts — key-value pairs.

These two data structures are used everywhere in the labs.

## Slices

```go
// Create a slice
numbers := []int{1, 2, 3}

// Append (grows the slice)
numbers = append(numbers, 4, 5)  // [1, 2, 3, 4, 5]

// Access by index
first := numbers[0]  // 1

// Length
fmt.Println(len(numbers))  // 5

// Loop
for i, v := range numbers {
    fmt.Printf("index %d: value %d\n", i, v)
}

// Slice a slice (like Python's list[1:3])
sub := numbers[1:3]  // [2, 3]
```

## Maps

```go
// Create a map
ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
}

// Add or update
ages["Charlie"] = 35

// Read (returns zero value if missing)
age := ages["Alice"]  // 25

// Check if key exists
age, ok := ages["Dave"]  // age=0, ok=false (Dave doesn't exist)
if ok {
    fmt.Println("Found:", age)
} else {
    fmt.Println("Not found")
}

// Delete
delete(ages, "Bob")

// Loop
for name, age := range ages {
    fmt.Printf("%s is %d\n", name, age)
}
```

## Important Gotcha: Maps Are References

```go
a := map[string]int{"x": 1}
b := a        // b points to the SAME map!
b["x"] = 99
fmt.Println(a["x"])  // 99 — a changed too!
```

To make an independent copy:
```go
b := make(map[string]int)
for k, v := range a {
    b[k] = v
}
```

This matters in 6.824 — always copy maps in RPC replies!

## Exercise

Open `main.go` and build a word frequency counter.
