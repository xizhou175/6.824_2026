# Lab 3: Raft

Source: https://pdos.csail.mit.edu/6.824/labs/lab-raft1.html

## Overview
Implement Raft, a replicated state machine protocol for fault-tolerant distributed systems. Four parts with incremental deadlines.

Implementation file: `src/raft1/raft.go`

## Part 3A: Leader Election (Moderate)

### Requirements
- Single leader election on startup
- Leader remains stable without failures
- New leader election within 5 seconds of old leader failure
- Heartbeat RPCs no more than 10 times per second

### Implementation Tasks
- Add leader election state variables (Figure 2)
- Define RequestVoteArgs/Reply structures
- Background goroutine for periodic leader election
- RequestVote() RPC handler
- AppendEntries RPC for heartbeats
- GetState() method

### Tips
- Use Go's `rand` package for election timeout randomization
- Use goroutines with `time.Sleep()` loops, NOT `time.Timer`/`time.Ticker`
- Only capitalized struct fields are sent via RPC

### Tests
```
TestInitialElection3A, TestReElection3A, TestManyElections3A
```

## Part 3B: Log Replication (Hard)

### Requirements
- Implement `Start()` for new log entries
- Send/receive log entries via AppendEntries RPCs
- Commit entries once replicated across majority
- Apply committed entries to `applyCh`
- Election restriction (Section 5.4.1)

### Tips
- Use 0-indexed log with dummy entry at index 0 (term 0)
- Implement efficient log backtracking (XTerm/XIndex/XLen)
- Avoid tight loops; use condition variables or `time.Sleep(10ms)`

### Tests
```
TestBasicAgree3B, TestRPCBytes3B, TestFollowerFailure3B,
TestLeaderFailure3B, TestFailAgree3B, TestFailNoAgree3B,
TestConcurrentStarts3B, TestRejoin3B, TestBackup3B, TestCount3B
```

## Part 3C: Persistence (Hard)

### Requirements
- Save persistent state per Figure 2 (currentTerm, votedFor, log[])
- Restore state upon restart
- Use Persister's `ReadRaftState()` and `Save()` methods
- Use `labgob` encoder for serialization

### Tips
- Insert `persist()` calls at all state change points
- Pass nil as second `persister.Save()` argument initially
- Implement XTerm/XIndex/XLen rejection optimization

### Tests
```
TestPersist13C, TestPersist23C, TestPersist33C, TestFigure83C,
TestUnreliableAgree3C, TestFigure8Unreliable3C,
TestReliableChurn3C, TestUnreliableChurn3C
```

## Part 3D: Log Compaction (Hard)

### Requirements
- Implement `Snapshot(index, snapshot)` function
- Implement InstallSnapshot RPC
- Discard log entries preceding snapshot
- Persist snapshots alongside Raft state

### Tips
- Start with code storing complete log, then trim it
- Send entire snapshot in single RPC (no chunking)
- Ensure GC can reclaim discarded entries
- Call `persister.ReadSnapshot()` in `Make()`

### Performance Targets
- Full Lab 3: ~6 minutes real time (without -race)
- With -race: ~10 minutes

### Tests
```
TestSnapshotBasic3D, TestSnapshotInstall3D,
TestSnapshotInstallUnreliable3D, TestSnapshotInstallCrash3D,
TestSnapshotInstallUnCrash3D, TestSnapshotAllCrash3D, TestSnapshotInit3D
```

## General Requirements
- Pass all tests with `-race` flag
- Follow extended Raft paper design
- Max 600 seconds for complete test suite, 120 seconds per test
