# 03: Mutexes (Locks)

## The Idea

Imagine a shared notebook in an office. Two people try to write on the same page at the same time — the result is a mess. A **mutex** (mutual exclusion) is like a "writing pen" that only one person can hold. If you want to write, you grab the pen. Others wait until you put it down.

In Go, `sync.Mutex` is that pen.

## The Problem Without Locks

```go
counter := 0
for i := 0; i < 1000; i++ {
    go func() {
        counter++  // BUG! Multiple goroutines read+write at the same time
    }()
}
// counter might be 987, 993, or any random number — NOT 1000
```

Two goroutines might both read `counter = 5`, both add 1, both write `6`. One increment is lost.

## The Fix: sync.Mutex

```go
var mu sync.Mutex
counter := 0

for i := 0; i < 1000; i++ {
    go func() {
        mu.Lock()         // grab the pen — others must wait
        counter++         // safe! only one goroutine runs this at a time
        mu.Unlock()       // put the pen down — next person can go
    }()
}
```

## Always Use defer

What if your code panics or returns early between Lock and Unlock? Deadlock.
`defer` guarantees Unlock runs when the function exits, no matter what.

```go
func (s *Server) GetCount() int {
    s.mu.Lock()
    defer s.mu.Unlock()  // runs when GetCount() returns
    return s.count
}
```

This pattern appears 30+ times in the 6.824 codebase. Memorize it.

## Common Bugs

| Bug | What Happens | Fix |
|-----|-------------|-----|
| Forget to Unlock | Program freezes (deadlock) | Always use `defer mu.Unlock()` |
| Lock while calling RPC | RPC might never return = deadlock | Unlock before RPC, re-lock after |
| Read without locking | Random wrong values (race) | Lock for reads AND writes |

## Detecting Races

Go has a built-in race detector. Always test with it:
```bash
go test -race
go run -race main.go
```

## Exercise

Open `main.go` and fix a broken concurrent counter.
Run `go test -race` to verify your fix.
