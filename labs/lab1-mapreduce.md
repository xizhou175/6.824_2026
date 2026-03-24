# Lab 1: MapReduce

Source: https://pdos.csail.mit.edu/6.824/labs/lab-mr.html

## Overview
Build a distributed MapReduce system with two components: a coordinator process and worker processes that communicate via RPC.

## Implementation Files
- `mr/coordinator.go` - Coordinator logic
- `mr/worker.go` - Worker logic
- `mr/rpc.go` - RPC definitions
- Do NOT modify `main/mrcoordinator.go` or `main/mrworker.go`

## System Architecture
- One coordinator managing task distribution
- Multiple worker processes executing in parallel on a single machine
- Workers request tasks, process data, write output, and report completion
- Coordinator detects worker failures within 10 seconds and reassigns tasks

## Map Phase
- Divide intermediate keys into buckets for nReduce reduce tasks
- Each mapper creates nReduce intermediate files
- Naming convention: `mr-X-Y` (X = map task number, Y = reduce task number)

## Reduce Phase
- Workers produce output in files named `mr-out-X`
- Each line uses format: `"%v %v"` for key-value pairs
- Output must match sequential implementation results

## Worker Behavior
- Loop requesting tasks from coordinator
- Read input files, execute Map/Reduce functions
- Write results to files
- Terminate when coordinator becomes unreachable (job complete)

## Coordinator Requirements
- Implement `Done()` method returning true when MapReduce completes
- Track task progress and worker status
- Reassign tasks if workers don't respond within 10 seconds
- Handle concurrent RPC requests with proper locking

## Critical Implementation Details

### Data Format
Use JSON encoding for intermediate key-value storage:
```go
// Write
enc := json.NewEncoder(file)
enc.Encode(&kv)

// Read
dec := json.NewDecoder(file)
dec.Decode(&kv)
```

### File Safety
Use `os.CreateTemp()` for temporary files and `os.Rename()` for atomic completion, preventing partial file observation during crashes.

### RPC
- Only capitalize struct field names for RPC transmission
- Initialize reply structures with default values before calls

### Hash Function
Use `ihash(key)` function to assign keys to reduce tasks.

## Testing
Run `make mr` in src/ directory. Tests validate:
- Correct output for word-count and indexing applications
- Parallel Map and Reduce execution
- Crash recovery with worker failures
