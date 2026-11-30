// Go supports _interfaces_, which are named collections of method signatures.
package main

import (
	"fmt"
	"math"
)

type Abser interface {
	Abs() float64
}

func main() {
	var a Abser // a is an interface type variable that can hold any value that implements the Abser interface
	f := MyFloat(-math.Sqrt2) // f is a MyFloat type, which implements the Abser interface
	v := Vertex{3, 4} // v is a Vertex type

	//we can assign values of types that implement the Abser interface to the interface variable a
	a = f  // a MyFloat implements Abser -> a can hold f
	a = &v // a *Vertex implements Abser -> a can hold &v

	// In the following line, v is a Vertex (not *Vertex) and does NOT implement Abser.
	a = v // This will cause a compile-time error: cannot use v (variable of type Vertex) as Abser value in assignment: Vertex does not implement Abser (Abs method has pointer receiver)

	fmt.Println(a.Abs())
}

type MyFloat float64

// Abs method is defined on MyFloat type, which implements the Abser interface
func (f MyFloat) Abs() float64 {
	if f < 0 {
		return float64(-f)
	}
	return float64(f)
}

type Vertex struct {
	X, Y float64
}

// Abs method is defined on *Vertex type, which implements the Abser interface
func (v *Vertex) Abs() float64 {
	return math.Sqrt(v.X*v.X + v.Y*v.Y)
}
