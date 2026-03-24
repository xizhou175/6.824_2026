# Go Study Guide for MIT 6.5840 Labs

A focused guide to the Go concepts you'll need, organized by **priority** and mapped to which labs use them. Study these topics in order — each section builds on the previous ones.

---

## 🔴 Priority 1: Must-Know Before Starting (All Labs)

### 1. Structs & Pointer Receivers

Every lab revolves around struct types with methods. You'll define server and client state as structs.

```go
// From raft1/raft.go — the core Raft peer struct
type Raft struct {
    mu        sync.Mutex          // Lock to protect shared access
    peers     []*labrpc.ClientEnd // RPC end points of all peers
    persister *tester.Persister   // Persistent state storage
    me        int                 // this peer's index
}

// Pointer receiver — ALWAYS use *T receiver for methods that modify state
func (rf *Raft) GetState() (int, bool) { ... }
```

> [!IMPORTANT]
> **Capitalization matters!** Capitalized fields/methods are exported (public). The RPC system will **silently ignore** lowercase fields. This is the #1 source of mysterious bugs.

**Study:** [A Tour of Go — Methods](https://go.dev/tour/methods/1) through [Pointer Receivers](https://go.dev/tour/methods/4)

---

### 2. Goroutines & [go](file:///d:/Learning/MIT-6.824/6.5840/src/mr/rpc.go) keyword

Labs require spawning background threads for election timers, heartbeats, log appliers, etc.

```go
// From raft1/raft.go — ticker runs in background forever
func Make(...) raftapi.Raft {
    rf := &Raft{}
    // ...
    go rf.ticker()  // ← fire-and-forget background goroutine
    return rf
}

// From labrpc.go — anonymous goroutine (closure)
go func() {
    r := server.dispatch(servername, req)
    ech <- r
}()
```

**Key patterns in the labs:**
- `go rf.ticker()` — long-running background loop
- `go func() { ... }()` — anonymous goroutine (closure) for one-off tasks
- Spawning goroutines per-peer for parallel RPCs

**Study:** [A Tour of Go — Goroutines](https://go.dev/tour/concurrency/1)

---

### 3. Mutexes: `sync.Mutex` & `defer mu.Unlock()`

This is the **#1 concurrency pattern** in every lab file.

```go
// Pattern seen 30+ times across the codebase
func (rn *Network) Reliable(yes bool) {
    rn.mu.Lock()
    defer rn.mu.Unlock()   // ← ALWAYS use defer for safety
    rn.reliable = yes
}

// From kvsrv1/server.go
type KVServer struct {
    mu sync.Mutex    // protects all shared state below
    // your fields here...
}
```

> [!CAUTION]
> **Common bugs:**
> - Forgetting to unlock → deadlock
> - Holding mutex while calling RPC → deadlock (RPC may never return)
> - Not holding mutex when reading shared state → race condition
>
> **Always run tests with `go test -race`** to catch data races!

**Study:** [Go by Example — Mutexes](https://gobyexample.com/mutexes)

---

### 4. Channels & `select`

Channels coordinate goroutines. Critical in `labrpc` (the test framework you'll use) and Raft's `applyCh`.

```go
// From raftapi — your Raft sends committed entries here
applyCh chan raftapi.ApplyMsg

// From labrpc.go — select waits on multiple channels
select {
case e.ch <- req:       // send request
    // sent successfully
case <-e.done:          // network destroyed
    return false
}
```

**Core channel patterns in labs:**
| Pattern | Where Used | Purpose |
|---------|-----------|---------|
| `ch <- value` | applyCh, RPC replies | Send data |
| `value := <-ch` | Reading applyCh | Receive data |
| `select { case... }` | labrpc, timeouts | Wait on multiple channels |
| `make(chan Type)` | Unbuffered channel | Synchronization point |
| `make(chan Type, N)` | Buffered channel | Async queue |

**Study:** [A Tour of Go — Channels](https://go.dev/tour/concurrency/2) through [Select](https://go.dev/tour/concurrency/5)

---

### 5. Slices & Maps

Used everywhere for logs, peer lists, key-value stores.

```go
// Raft's peer list is a slice
peers []*labrpc.ClientEnd

// Maps for the KV server, network connections
services map[string]*Service
data     map[string]string           // your KV store

// Common operations you'll use
kva = append(kva, kv)               // grow a slice
value, ok := myMap[key]             // check if key exists
delete(myMap, key)                  // remove from map
for i, v := range mySlice { ... }   // iterate
```

**Study:** [A Tour of Go — Slices](https://go.dev/tour/moretypes/7), [Maps](https://go.dev/tour/moretypes/19)

---

## 🟡 Priority 2: Needed for Lab 1 (MapReduce)

### 6. RPC (Remote Procedure Calls)

Lab 1 uses Go's built-in `net/rpc`. Later labs use `labrpc` (simulated, channel-based RPC with the same API).

```go
// Define args/reply structs (ALL fields must be Capitalized!)
type PutArgs struct {
    Key     string
    Value   string
    Version Tversion
}

// Server handler — pointer args, pointer reply, no return value
func (kv *KVServer) Get(args *rpc.GetArgs, reply *rpc.GetReply) {
    // fill in reply
}

// Client call
ok := ck.clnt.Call(ck.server, "KVServer.Get", &args, &reply)
if !ok {
    // RPC failed — retry or handle error
}
```

> [!TIP]
> The [call()](file:///d:/Learning/MIT-6.824/6.5840/src/mr/worker.go#67-84) helper in [mr/worker.go](file:///d:/Learning/MIT-6.824/6.5840/src/mr/worker.go) is a complete example of making RPC calls. Study it!

**Study:** [Go RPC documentation](https://pkg.go.dev/net/rpc)

---

### 7. File I/O, JSON, & String Processing

MapReduce workers need to read input files, write intermediate/output files.

```go
import (
    "os"           // os.Open, os.Create, os.ReadFile, os.Remove
    "io"           // io.ReadAll (replaces ioutil)
    "encoding/json" // json.NewEncoder, json.NewDecoder
    "fmt"          // fmt.Sprintf, fmt.Fprintf
    "sort"         // sort.Strings, sort.Slice
    "strings"      // strings.FieldsFunc
    "strconv"      // strconv.Itoa, strconv.Atoi
)

// Atomic file write pattern (important for crash safety!)
tmpFile, _ := os.CreateTemp("", "mr-tmp-*")
// ... write to tmpFile ...
tmpFile.Close()
os.Rename(tmpFile.Name(), finalName)  // atomic on most OSes
```

---

### 8. Closures & Function Values

MapReduce passes map/reduce functions as arguments. Closures capture outer variables.

```go
// mr/worker.go — Map and Reduce are function parameters
func Worker(sockname string,
    mapf func(string, string) []KeyValue,     // ← function type
    reducef func(string, []string) string) {
    // call mapf(...) and reducef(...)
}

// Closure pitfall with goroutines in loops:
for i := 0; i < len(rf.peers); i++ {
    go func(server int) {   // ← pass i as argument!
        rf.sendRequestVote(server, &args, &reply)
    }(i)                    // ← capture value, not variable
}
```

> [!WARNING]
> Never use `go func() { use(i) }()` inside a loop — the goroutine captures the variable `i`, not its value. Always pass it as a parameter: `go func(i int) { use(i) }(i)`.

---

## 🟢 Priority 3: Needed for Labs 3+ (Raft, KVRaft)

### 9. Interfaces

Raft implements the `raftapi.Raft` interface. KVServer implements `rsm.StateMachine`.

```go
// raftapi/raftapi.go — your Raft must implement this
type Raft interface {
    Start(command interface{}) (int, int, bool)
    GetState() (int, bool)
    Snapshot(index int, snapshot []byte)
    PersistBytes() int
}

// rsm/rsm.go — your KV server implements this
type StateMachine interface {
    DoOp(any) any
    Snapshot() []byte
    Restore([]byte)
}
```

**Study:** [A Tour of Go — Interfaces](https://go.dev/tour/methods/9)

---

### 10. Type Assertions & `interface{}`/`any`

Raft's [Start()](file:///d:/Learning/MIT-6.824/6.5840/src/raftapi/raftapi.go#5-8) takes `interface{}` (any type). You'll need type assertions to extract concrete types.

```go
// Raft accepts any command
func (rf *Raft) Start(command interface{}) (int, int, bool)

// KVRaft's DoOp must inspect what type of request it received
func (kv *KVServer) DoOp(req any) any {
    switch r := req.(type) {       // ← type switch
    case rpc.GetArgs:
        // handle Get
    case rpc.PutArgs:
        // handle Put
    }
    return nil
}

// Type assertion (single type)
reply := result.(rpc.GetReply)  // panics if wrong type
reply, ok := result.(rpc.GetReply)  // safe version
```

**Study:** [A Tour of Go — Type Assertions](https://go.dev/tour/methods/15), [Type Switches](https://go.dev/tour/methods/16)

---

### 11. Encoding with `labgob` (Persistence)

Raft must persist state to survive crashes. Use `labgob` (a wrapper around `encoding/gob`).

```go
// SAVE persistent state (from raft1/raft.go comments)
w := new(bytes.Buffer)
e := labgob.NewEncoder(w)
e.Encode(rf.currentTerm)
e.Encode(rf.votedFor)
e.Encode(rf.log)
data := w.Bytes()
rf.persister.Save(data, nil)

// RESTORE persistent state
r := bytes.NewBuffer(data)
d := labgob.NewDecoder(r)
var currentTerm int
var votedFor int
d.Decode(&currentTerm)
d.Decode(&votedFor)
```

> [!IMPORTANT]
> You must call `labgob.Register(YourType{})` for any type passed through RPCs or encoded/decoded. See [kvraft1/server.go](file:///d:/Learning/MIT-6.824/6.5840/src/kvraft1/server.go) line 55-57 for examples.

---

### 12. [time](file:///C:/Users/rli/AppData/Local/Temp/convert_vtt_to_md.py#24-30) Package & Timers

Election timeouts, heartbeat intervals, and periodic tasks all use the [time](file:///C:/Users/rli/AppData/Local/Temp/convert_vtt_to_md.py#24-30) package.

```go
// Sleep for random election timeout (from raft1/raft.go)
ms := 50 + (rand.Int63() % 300)
time.Sleep(time.Duration(ms) * time.Millisecond)

// Current time for timeout checking
lastHeard := time.Now()
if time.Since(lastHeard) > electionTimeout { ... }

// Delayed execution (used in labrpc)
time.AfterFunc(time.Duration(ms)*time.Millisecond, func() {
    req.replyCh <- replyMsg{false, nil}
})
```

---

### 13. `sync/atomic`

For lock-free counters and flags (used in `labrpc`, sometimes useful in your code).

```go
atomic.AddInt32(&rn.count, 1)       // thread-safe increment
x := atomic.LoadInt32(&rn.count)    // thread-safe read
```

---

## 📋 Quick Reference: Concepts by Lab

| Concept | Lab 1 | Lab 2 | Lab 3 | Lab 4 | Lab 5 |
|---------|:-----:|:-----:|:-----:|:-----:|:-----:|
| Structs & Methods | ✅ | ✅ | ✅ | ✅ | ✅ |
| Goroutines | ✅ | ✅ | ✅ | ✅ | ✅ |
| Mutex & defer | ✅ | ✅ | ✅ | ✅ | ✅ |
| Channels & select | | ✅ | ✅ | ✅ | ✅ |
| RPC | ✅ | ✅ | ✅ | ✅ | ✅ |
| File I/O & JSON | ✅ | | | | |
| Closures | ✅ | ✅ | ✅ | ✅ | ✅ |
| Interfaces | | ✅ | ✅ | ✅ | ✅ |
| Type assertions | | | | ✅ | ✅ |
| labgob encoding | | | ✅ | ✅ | ✅ |
| time package | | | ✅ | ✅ | ✅ |

---

## 🚀 Recommended Study Path

1. **[A Tour of Go](https://go.dev/tour/)** — Complete the entire tour (~2 hours). Non-negotiable.
2. **[Go by Example](https://gobyexample.com/)** — Focus on: goroutines, channels, select, mutexes, defer, interfaces
3. **Read these lab files** in order:
   - [wc.go](file:///d:/Learning/MIT-6.824/6.5840/src/mrapps/wc.go) — simplest example: structs, slices, functions
   - [mr/worker.go](file:///d:/Learning/MIT-6.824/6.5840/src/mr/worker.go) — RPC calls, function types
   - [mr/coordinator.go](file:///d:/Learning/MIT-6.824/6.5840/src/mr/coordinator.go) — server setup pattern
   - [kvsrv1/rpc/rpc.go](file:///d:/Learning/MIT-6.824/6.5840/src/kvsrv1/rpc/rpc.go) — clean type definitions
   - [raft1/raft.go](file:///d:/Learning/MIT-6.824/6.5840/src/raft1/raft.go) — the big one; channels, goroutines, persistence
4. **Practice:** Write a simple concurrent Go program (e.g., parallel web crawler) before starting Lab 1

> [!TIP]
> Run `go test -race -count=1` on every lab. The race detector catches concurrency bugs that would otherwise be intermittent and impossible to debug.
