# 02: Goroutines

## The Idea

Imagine you're a chef. Normally you cook one dish at a time (sequential).
But you could start the rice, then while it cooks, chop vegetables (concurrent).
You're still one person, but you're doing multiple things by switching between them.

A **goroutine** is a lightweight thread. You start one by putting `go` before a function call.
Go can run thousands of goroutines efficiently — they're much cheaper than OS threads.

## Starting a Goroutine

```go
// Normal function call — waits until done
doWork()

// Goroutine — starts it and moves on immediately
go doWork()
```

That's it. One keyword: `go`.

## The Problem: Main Doesn't Wait

```go
func main() {
    go fmt.Println("Hello from goroutine!")
    fmt.Println("Hello from main!")
    // Program might exit before the goroutine prints!
}
```

The `main` function doesn't wait for goroutines to finish. When `main` returns, all goroutines die.

## Solution: sync.WaitGroup

A `WaitGroup` is like a counter. You say "I'm starting 3 tasks", and then wait until all 3 say "I'm done".

```go
var wg sync.WaitGroup

for i := 0; i < 3; i++ {
    wg.Add(1)          // "one more task starting"
    go func(id int) {
        defer wg.Done() // "this task is done" (runs when function exits)
        fmt.Println("Worker", id, "finished")
    }(i)               // pass i as argument (important! see exercise 08)
}

wg.Wait() // block here until all 3 call Done()
fmt.Println("All workers finished")
```

## Why This Matters for 6.824

In the labs, you'll use goroutines for:
- **Raft:** A background goroutine that checks election timeouts
- **Raft:** Sending RPCs to all peers in parallel (one goroutine per peer)
- **MapReduce:** Workers running tasks concurrently

## Exercise

Open `main.go` and simulate downloading files in parallel using goroutines.
