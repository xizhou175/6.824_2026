# 08: Closures & Function Values

## The Idea

In Go, functions are values — you can store them in variables, pass them as arguments,
and return them from other functions. A **closure** is a function that "remembers"
variables from outside its own body.

Think of it like a recipe card that also remembers which kitchen it was written in.

## Functions as Values

```go
// Store a function in a variable
add := func(a, b int) int {
    return a + b
}
result := add(3, 5)  // 8

// Pass a function as an argument
func apply(f func(int, int) int, a, b int) int {
    return f(a, b)
}
apply(add, 3, 5)  // 8
```

In Lab 1, `Worker()` receives `mapf` and `reducef` as function arguments.

## Closures: Capturing Variables

A closure can use variables from the function that created it:

```go
func makeCounter() func() int {
    count := 0                    // lives in makeCounter's scope
    return func() int {
        count++                   // the closure "captures" count
        return count
    }
}

counter := makeCounter()
fmt.Println(counter())  // 1
fmt.Println(counter())  // 2
fmt.Println(counter())  // 3
```

## THE BIG GOTCHA: Closures in Loops

This is the #1 closure bug in Go, and it bites people in 6.824 labs:

```go
// BUG: All goroutines print the SAME value!
for i := 0; i < 5; i++ {
    go func() {
        fmt.Println(i)  // captures the variable i, not its value
    }()
}
// Might print: 5, 5, 5, 5, 5 (all see i's final value)

// FIX: Pass i as a parameter
for i := 0; i < 5; i++ {
    go func(id int) {
        fmt.Println(id)  // id is a copy, safe!
    }(i)                 // pass current value of i
}
// Prints: 0, 1, 2, 3, 4 (in some order)
```

In Raft, you'll send RPCs to all peers in a loop. Always pass the peer index as a parameter.

## Exercise

Open `main.go` — use closures to build a parallel task runner.
