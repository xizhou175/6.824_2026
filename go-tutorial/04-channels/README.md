# 04: Channels & Select

## The Idea

Goroutines are like workers in a factory. **Channels** are conveyor belts between them.
One worker puts items on the belt, another picks them up. They don't need to know about
each other — they just use the belt.

## Creating and Using Channels

```go
// Make a channel that carries integers
ch := make(chan int)

// Send a value into the channel (blocks until someone receives)
ch <- 42

// Receive a value from the channel (blocks until someone sends)
value := <-ch
```

## Unbuffered vs Buffered

```go
// Unbuffered — sender waits until receiver is ready (like a handshake)
ch := make(chan int)

// Buffered — can hold N items before blocking (like a mailbox)
ch := make(chan int, 5)  // can hold 5 items
```

## Common Pattern: Collect Results

```go
ch := make(chan string)

// Launch 3 workers, each sends a result
for i := 0; i < 3; i++ {
    go func(id int) {
        result := fmt.Sprintf("result from worker %d", id)
        ch <- result   // send result back
    }(i)
}

// Collect all 3 results
for i := 0; i < 3; i++ {
    fmt.Println(<-ch)  // receive one result
}
```

## Select: Wait on Multiple Channels

`select` is like a switch statement for channels. It waits until ONE of them is ready:

```go
select {
case msg := <-inbox:
    fmt.Println("Got message:", msg)
case <-time.After(5 * time.Second):
    fmt.Println("Timed out — no message in 5 seconds")
}
```

This is how Raft handles election timeouts — either you get a heartbeat, or you time out and start an election.

## Closing Channels

```go
close(ch)  // signals "no more values coming"

// Receivers can detect closure
value, ok := <-ch  // ok is false if channel is closed

// Range over channel until closed
for value := range ch {
    fmt.Println(value)
}
```

## Why This Matters for 6.824

- **applyCh**: Raft sends committed log entries through a channel
- **RPC replies**: Goroutines send RPC results back via channels
- **select + timeout**: Election timeout logic in Raft

## Exercise

Open `main.go` and build a pipeline: generator -> squarer -> printer, connected by channels.
