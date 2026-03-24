# Lab 5: Sharded Key/Value Service

Source: https://pdos.csail.mit.edu/6.824/labs/lab-shard1.html

## Overview
Build a distributed key/value storage system with sharding across multiple Raft-replicated server groups. Handle shard migration, controller failures, and concurrent reconfigurations while maintaining linearizability.

## Core Components
- **Shardgrps**: Raft-replicated server groups storing KV pairs for specific shards
- **Controller**: Manages configuration changes and shard migration
- **Clerk**: Client interface for Get/Put operations
- **ShardCtrler**: Stores configurations in kvsrv (from Lab 2)

## Part A: Basic Sharding

### Tasks
1. Implement `InitConfig` and `Query` methods using `shardcfg.FromString()`/`String()`
2. Create shardgrp server and clerk (adapt Lab 4 kvraft code)
3. Build system clerk using `shardcfg.Key2Shard()` for routing

### Shard Movement (freeze-install-delete)
1. Freeze shard at source (rejects Puts)
2. Install shard at destination
3. Delete frozen shard
4. Post new configuration

### Key Requirements
- Include `Num` in RPCs to reject duplicates
- Return `ErrWrongGroup` for misrouted requests

## Part B: Failed Controller Recovery
- Store current and next configurations in kvsrv
- During `InitController`, check for incomplete reconfigurations
- Controllers can repeat RPCs safely using Num-based deduplication

## Part C: Concurrent Controllers
- Ensure only one controller updates per Num using versioned Puts
- Handle multiple concurrent/partitioned controllers

## Part D: Custom Extension
Choose one enhancement:
- Replace kvsrv with kvraft in controller
- Implement exactly-once semantics
- Add Range function support
- Optimize Get with leases
- Support transactions within/across shards

Submit extension.md describing implementation.

## Testing
```bash
go test ./raft1
go test ./kvraft1
go test ./shardkv1
```
