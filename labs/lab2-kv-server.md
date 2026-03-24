# Lab 2: Key/Value Server

Source: https://pdos.csail.mit.edu/6.824/labs/lab-kvsrv1.html

## Overview
Build a single-machine key/value server that guarantees at-most-once semantics for Put operations and maintains linearizability.

## KV Server Architecture
The server maintains an in-memory map storing `(value, version)` tuples for each key.

### Put(key, value, version)
Conditionally installs or updates a value only if the version number matches the server's current version. On success, increments the version. Errors:
- `rpc.ErrVersion` - version mismatch on initial (non-retried) requests
- `rpc.ErrNoKey` - key doesn't exist when version > 0
- `rpc.ErrMaybe` - version mismatch on retried requests

### Get(key)
Retrieves current value and version. Returns `rpc.ErrNoKey` if key doesn't exist.

## Implementation Phases

### Phase 1: Reliable Network (Easy)
Implement basic RPC in `client.go` and `server.go`.
```bash
make RUN="-run Reliable" kvsrv1
```

### Phase 2: Lock Implementation (Moderate)
Create distributed locks using the KV server in `src/kvsrv1/lock/lock.go`.
- Generate unique identifier per lock client via `kvtest.RandValue(8)`
```bash
make RUN="-run Reliable" lock1
```

### Phase 3: Unreliable Network (Moderate)
Modify Clerk to retry failed RPCs. Sleep 100ms between retries.
- If Clerk receives `rpc.ErrVersion` for a retransmitted Put, return `rpc.ErrMaybe` instead.
```bash
make kvsrv1
```

### Phase 4: Lock with Unreliable Network (Easy)
Adapt lock implementation for retry-enabled Clerk.
```bash
make lock1
```

## File Structure
- `src/kvsrv1/client.go` - Clerk implementation
- `src/kvsrv1/server.go` - Server handlers
- `src/kvsrv1/rpc/rpc.go` - RPC definitions (read-only)
- `src/kvsrv1/lock/lock.go` - Lock implementation
