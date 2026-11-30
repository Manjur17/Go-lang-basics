// Go supports _methods_ defined on struct types or custom types .

package main

import "fmt"

type Vertex struct {
	X, Y float64
}

// This `Scale` method has a _receiver type_ of `*Vertex`.
func (v *Vertex) Scale(f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}

// This `ScaleFunc` function takes a pointer to a `Vertex` as an argument.
func ScaleFunc(v *Vertex, f float64) {
	v.X = v.X * f
	v.Y = v.Y * f
}


type rect struct {
	width, height int
}

// This `area` method has a _receiver type_ of `*rect`.
func (r *rect) area() int {
	return r.width * r.height
}

// Methods can be defined for either pointer or value
// receiver types. Here's an example of a value receiver.
func (r rect) perim() int {
	return 2*r.width + 2*r.height
}

func main() {
	r := rect{width: 10, height: 5}

	// Here we call the 2 methods defined for our struct.
	fmt.Println("area: ", r.area())
	fmt.Println("perim:", r.perim())

	// Go automatically handles conversion between values
	// and pointers for method calls. You may want to use
	// a pointer receiver type to avoid copying on method
	// calls or to allow the method to mutate the
	// receiving struct.
	rp := &r
	fmt.Println("area: ", rp.area())
	fmt.Println("perim:", rp.perim())

	v := Vertex{3, 4}
	v.Scale(2) //automatically takes the address of v to match the receiver type of Scale
	ScaleFunc(&v, 10) // Fixed: must pass '&v' explicitly to a regular function

	p := &Vertex{4, 3}
	p.Scale(3) //automatically dereferences p to match the receiver type of Scale
	ScaleFunc(p, 8) // Fixed: must pass 'p' explicitly to a regular function

	fmt.Println(v, p)
}
