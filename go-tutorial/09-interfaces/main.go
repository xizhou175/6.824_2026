package main

import (
	"fmt"
	"math"
)

// === EXERCISE: Shape Interface ===

// Shape is the interface — any type with Area() and Perimeter() qualifies.
type Shape interface {
	Area() float64
	Perimeter() float64
	Name() string
}

// TODO 1: Implement Circle.
// Fields: Radius float64
// Area = pi * r^2             (use math.Pi)
// Perimeter = 2 * pi * r
// Name returns "Circle"
//
// type Circle struct { ... }
// func (c Circle) Area() float64 { ... }
// func (c Circle) Perimeter() float64 { ... }
// func (c Circle) Name() string { ... }

// TODO 2: Implement Rectangle.
// Fields: Width, Height float64
// Area = width * height
// Perimeter = 2 * (width + height)
// Name returns "Rectangle"

// TODO 3: Implement Triangle.
// Fields: A, B, C float64 (three side lengths)
// Area: use Heron's formula:
//   s = (A + B + C) / 2
//   area = sqrt(s * (s-A) * (s-B) * (s-C))
// Perimeter = A + B + C
// Name returns "Triangle"

// PrintInfo takes ANY Shape and prints its details.
// This is already done — it works with any type that implements Shape.
func PrintInfo(s Shape) {
	fmt.Printf("%s: area=%.2f, perimeter=%.2f\n", s.Name(), s.Area(), s.Perimeter())
}

// LargestShape returns the shape with the biggest area.
// TODO 4: Implement this function.
// Loop through shapes, track the one with the largest Area().
//
// func LargestShape(shapes []Shape) Shape {
//     ...
// }

func main() {
	// Uncomment after completing the TODOs:

	// shapes := []Shape{
	//     Circle{Radius: 5},
	//     Rectangle{Width: 10, Height: 3},
	//     Triangle{A: 3, B: 4, C: 5},
	// }
	//
	// fmt.Println("=== All Shapes ===")
	// for _, s := range shapes {
	//     PrintInfo(s)
	// }
	//
	// fmt.Println("\n=== Largest Shape ===")
	// biggest := LargestShape(shapes)
	// PrintInfo(biggest)

	_ = math.Pi
	fmt.Println("Complete the TODOs!")
}
