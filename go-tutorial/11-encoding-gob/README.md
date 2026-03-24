# 11: Encoding with gob (Serialization)

## The Idea

Imagine you need to mail a LEGO castle to a friend. You can't send it assembled —
you take it apart (serialize), put the pieces in a box, mail it, and your friend
rebuilds it (deserialize).

**Serialization** = converting data structures into bytes (for saving to disk or sending over network).
**Deserialization** = converting bytes back into data structures.

Go's `encoding/gob` package does this. The 6.824 labs use `labgob` (a thin wrapper around gob).

## Encoding (Saving)

```go
import (
    "bytes"
    "encoding/gob"
)

// Save data to bytes
var buf bytes.Buffer
enc := gob.NewEncoder(&buf)
enc.Encode(42)              // encode an int
enc.Encode("hello")         // encode a string
enc.Encode(MyStruct{...})   // encode a struct

data := buf.Bytes()  // raw bytes you can save to disk
```

## Decoding (Loading)

```go
// Load data from bytes
r := bytes.NewBuffer(data)
dec := gob.NewDecoder(r)

var num int
dec.Decode(&num)       // pass a pointer!

var s string
dec.Decode(&s)

var ms MyStruct
dec.Decode(&ms)
```

## Important Rules

1. **Encode and decode in the same order** — it's like a queue
2. **Struct fields must be Capitalized** — lowercase fields are invisible to gob
3. **Always pass pointers to Decode** — `dec.Decode(&myVar)`

## Why This Matters for 6.824

Raft must persist its state (currentTerm, votedFor, log) to survive crashes:

```go
// Save (in persist())
w := new(bytes.Buffer)
e := labgob.NewEncoder(w)
e.Encode(rf.currentTerm)
e.Encode(rf.votedFor)
e.Encode(rf.log)
rf.persister.Save(w.Bytes(), nil)

// Restore (in readPersist())
r := bytes.NewBuffer(data)
d := labgob.NewDecoder(r)
d.Decode(&rf.currentTerm)
d.Decode(&rf.votedFor)
d.Decode(&rf.log)
```

## Exercise

Open `main.go` — save and load a game state using gob encoding.
