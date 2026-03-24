# 12: Time Package & Timers

## The Idea

Distributed systems are obsessed with time. Raft uses timeouts to detect dead leaders.
If you don't hear from the leader for X milliseconds, start an election.

## Key Functions

```go
import "time"

// Sleep for a duration
time.Sleep(500 * time.Millisecond)
time.Sleep(2 * time.Second)

// Current time
now := time.Now()

// Time elapsed since a moment
elapsed := time.Since(now)
fmt.Println("That took:", elapsed)

// Check if enough time has passed
if time.Since(lastHeartbeat) > 300*time.Millisecond {
    fmt.Println("Leader is probably dead, start election!")
}

// Random duration (for election timeouts)
ms := 150 + rand.Intn(150)  // random 150-300ms
timeout := time.Duration(ms) * time.Millisecond
```

## Periodic Tasks (Ticker Pattern)

In Raft, you need a goroutine that periodically checks things:

```go
func (rf *Raft) ticker() {
    for !rf.killed() {
        // Check if election timeout has elapsed
        // If so, start an election
        time.Sleep(10 * time.Millisecond)  // check every 10ms
    }
}
```

## Timeout with Select

```go
select {
case result := <-ch:
    fmt.Println("Got result:", result)
case <-time.After(5 * time.Second):
    fmt.Println("Timed out!")
}
```

## Exercise

Open `main.go` — build an election timeout simulator that models Raft's leader election timing.
