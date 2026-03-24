# 09: Interfaces

## The Idea

An **interface** is a contract. It says "anything that has these methods qualifies."

Think of a USB port. It doesn't care if you plug in a mouse, keyboard, or flash drive.
It just needs something that follows the USB rules. That's an interface.

## Defining and Implementing

```go
// The contract: anything with an Area() method is a Shape
type Shape interface {
    Area() float64
}

// Circle implements Shape (it has an Area method)
type Circle struct {
    Radius float64
}
func (c Circle) Area() float64 {
    return 3.14159 * c.Radius * c.Radius
}

// Rectangle also implements Shape
type Rectangle struct {
    Width, Height float64
}
func (r Rectangle) Area() float64 {
    return r.Width * r.Height
}
```

## The Magic: No "implements" Keyword

In Java: `class Circle implements Shape`
In Go: **nothing!** If your struct has all the methods, it automatically satisfies the interface.

```go
// This function accepts ANY Shape
func PrintArea(s Shape) {
    fmt.Printf("Area: %.2f\n", s.Area())
}

PrintArea(Circle{Radius: 5})       // works!
PrintArea(Rectangle{10, 3})        // works!
```

## Why This Matters for 6.824

Your Raft must implement the `raftapi.Raft` interface:
```go
type Raft interface {
    Start(command interface{}) (int, int, bool)
    GetState() (int, bool)
    Snapshot(index int, snapshot []byte)
    PersistBytes() int
}
```

Your KV server must implement `rsm.StateMachine`:
```go
type StateMachine interface {
    DoOp(any) any
    Snapshot() []byte
    Restore([]byte)
}
```

If you're missing any method, Go won't compile — it tells you exactly which method is missing.

## Exercise

Open `main.go` — implement a Shape interface with Circle and Rectangle.
