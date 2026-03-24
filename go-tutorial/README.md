# Go Tutorial for MIT 6.824 Distributed Systems Labs

A hands-on Go tutorial designed for programmers who know other languages but are new to Go.
Each exercise teaches one concept you'll need for the 6.824 labs.

## How to Use

1. Go into each numbered folder in order
2. Read the `README.md` to understand the concept
3. Open `main.go` — it has `// TODO:` markers where you write code
4. Run your code: `go run main.go`
5. Check `solution.go` if you get stuck

## Prerequisites

- Go installed (`go version` should work in your terminal)
- Any code editor
- Basic programming experience in any language (Python, Java, C, etc.)

## Exercise List

| # | Topic | Lab Relevance | Difficulty |
|---|-------|--------------|------------|
| 01 | Structs & Methods | All labs | Easy |
| 02 | Goroutines | All labs | Easy |
| 03 | Mutexes | All labs | Medium |
| 04 | Channels & Select | Labs 2-5 | Medium |
| 05 | Slices & Maps | All labs | Easy |
| 06 | RPC | All labs | Medium |
| 07 | File I/O & JSON | Lab 1 | Easy |
| 08 | Closures | All labs | Medium |
| 09 | Interfaces | Labs 2-5 | Medium |
| 10 | Type Assertions | Labs 4-5 | Medium |
| 11 | Encoding (gob) | Labs 3-5 | Easy |
| 12 | Time & Timers | Labs 3-5 | Easy |
| 13 | Mini-Project: KV Store | Prep for Lab 1-2 | Hard |

## Running Tests (where available)

```bash
cd 03-mutexes && go test -race
cd 13-mini-project && go test -race
```

The `-race` flag detects concurrency bugs. Always use it — the 6.824 labs require it.
