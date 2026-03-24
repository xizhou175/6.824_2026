# 10: Type Assertions & `any`

## The Idea

Sometimes you have a box labeled "something" (the `any` type) and you need to open it
to see what's actually inside. Is it a string? A number? A struct?

A **type assertion** is how you open the box and check.

## The `any` Type

`any` (same as `interface{}`) can hold any value:

```go
var x any
x = 42          // it's an int
x = "hello"     // now it's a string
x = []int{1,2}  // now it's a slice
```

You use `any` when a function needs to accept different types. Raft's `Start()` takes
`interface{}` because it doesn't care what commands look like.

## Type Assertion

```go
var x any = "hello"

// Assert that x is a string
s := x.(string)    // s = "hello"
fmt.Println(s)

// What if you're wrong?
n := x.(int)       // PANIC! x is not an int
```

## Safe Type Assertion

```go
s, ok := x.(string)
if ok {
    fmt.Println("It's a string:", s)
} else {
    fmt.Println("Not a string")
}
```

## Type Switch (Most Useful!)

When you need to handle multiple possible types:

```go
func describe(x any) string {
    switch v := x.(type) {
    case int:
        return fmt.Sprintf("integer: %d", v)
    case string:
        return fmt.Sprintf("string: %q", v)
    case bool:
        return fmt.Sprintf("boolean: %v", v)
    default:
        return fmt.Sprintf("unknown type: %T", v)
    }
}
```

## Why This Matters for 6.824

In KVRaft (Lab 4), your `DoOp` method receives `any` and must figure out what kind of request it is:

```go
func (kv *KVServer) DoOp(req any) any {
    switch r := req.(type) {
    case rpc.GetArgs:
        // handle Get
    case rpc.PutArgs:
        // handle Put
    }
}
```

## Exercise

Open `main.go` — build a message dispatcher that handles different message types.
