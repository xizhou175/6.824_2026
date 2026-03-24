# 01: Structs & Methods

## The Idea (No Jargon)

Think of a **struct** as a form you fill out. A "Student" form has fields like Name, Age, GPA.
A **method** is an action that form can do — like "introduce yourself".

In Python you'd write a `class`. In Go, you write a `struct` + methods attached to it.

## Basic Struct

```go
// Define a struct — like a blueprint
type Student struct {
    Name string
    Age  int
    GPA  float64
}

// Create one
s := Student{Name: "Alice", Age: 20, GPA: 3.8}
fmt.Println(s.Name) // "Alice"
```

## Methods

A method is a function attached to a struct. You put the struct in parentheses before the function name:

```go
func (s Student) Greet() string {
    return "Hi, I'm " + s.Name
}

// Use it
fmt.Println(s.Greet()) // "Hi, I'm Alice"
```

## Pointer Receivers (Important!)

If your method needs to **change** the struct's data, use a `*` (pointer receiver):

```go
// WITHOUT pointer — changes are lost (like passing a photocopy)
func (s Student) SetAge(age int) {
    s.Age = age  // this changes the COPY, not the original!
}

// WITH pointer — changes stick (like passing the original document)
func (s *Student) SetAge(age int) {
    s.Age = age  // this changes the real struct
}
```

**Rule of thumb:** If a method changes data, use `*`. In the 6.824 labs, almost every method uses `*`.

## Capitalization = Public/Private

```go
type Server struct {
    Name   string  // Capitalized = other packages CAN see this
    secret string  // lowercase = only this package can see this
}
```

This matters a LOT for RPC — the RPC system can only send capitalized fields!

## Exercise

Open `main.go` and complete the TODOs to build a BankAccount struct.
