# Lab 4: Fault-tolerant Key/Value Service

Source: https://pdos.csail.mit.edu/6.824/labs/lab-kvraft1.html

## Overview
Build a fault-tolerant key/value storage service using Raft from Lab 3. Maintains identical databases across multiple servers and processes requests as long as a majority remains operational.

## Part A: Replicated State Machine (Moderate/Hard)

Implement a server-agnostic replication layer in `rsm/rsm.go`:

### Submit() function
- Wraps client operations with unique identifiers
- Calls `raft.Start()` to replicate the operation
- Waits for execution and returns DoOp() result
- Returns `rpc.ErrWrongLeader` if not the leader

### Reader goroutine
- Reads from Raft's applyCh
- Passes committed operations to service's DoOp()
- Routes results back to waiting Submit() calls

### Sequence of Events
1. Client sends request to service leader
2. Service leader calls rsm.Submit(request)
3. rsm.Submit() calls raft.Start(), then waits
4. Raft commits and sends on all peers' applyChs
5. rsm reader calls service's DoOp()
6. On leader, reader hands DoOp() result to Submit()
7. Submit() returns value to service

## Part B: KV Service Without Snapshots (Moderate)

### Clerk (client.go)
- Adapt Lab 2 client code
- Track last successful leader
- Retry across servers on failure

### Server (server.go)
- Put() and Get() RPC handlers
- Submit requests via rsm.Submit()
- DoOp() for operation execution

### Key Requirements
- Every Get/Put must enter the Raft log
- Single execution per Put
- Return ErrMaybe on uncertain retries

## Part C: KV Service With Snapshots (Moderate)

### RSM Modifications
- Monitor Raft state size via `rf.PersistBytes()`
- Call `Raft.Snapshot()` when approaching maxraftstate
- Handle applyCh snapshot messages

### Server
- Implement `Snapshot()` to capture state
- Implement `Restore()` to load snapshots at startup
- Capitalize all snapshot structure fields

### Config
- `maxraftstate = -1` means snapshots not required
- Expected runtime: ~400s real, ~700s CPU for full Lab 4
