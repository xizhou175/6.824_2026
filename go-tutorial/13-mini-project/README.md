# 13: Mini-Project — Concurrent Key-Value Store

## Overview

This capstone exercise combines everything you've learned into a single project:
a concurrent, in-memory key-value store with a client-server architecture.

This is a simplified version of what you'll build in Labs 2-4.

## What You'll Build

```
Client ---RPC---> Server
                    |
                    v
              KV Store (map)
              protected by mutex
```

**Features:**
- `Put(key, value)` — store a value
- `Get(key)` — retrieve a value
- `Delete(key)` — remove a value
- `List()` — get all keys
- Thread-safe (multiple clients at once)
- Persistence (save/load with gob)

## Concepts Used

| Concept | Where |
|---------|-------|
| Structs & Methods | KVServer, Clerk structs |
| Goroutines | Handling multiple clients |
| Mutex | Protecting the map |
| Channels | (optional) shutdown signal |
| Maps | The actual key-value store |
| RPC | Client-server communication |
| Encoding (gob) | Save/load state |
| Interfaces | (optional) storage backend |

## Exercise

1. Open `main.go` and implement the KVServer
2. Run `go test -race` to check your work
3. Check `solution.go` if stuck

## Test Commands

```bash
go test -race -v           # run all tests with race detector
go test -race -run Basic   # run just the basic test
```
