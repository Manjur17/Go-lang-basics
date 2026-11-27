package main

import (
	"fmt"
	"math"
)

func main() {
	var x, y int = 3, 4
	var f float64 = math.Sqrt(float64(x*x + y*y))
	var z uint = uint(f)

	// Print values with specific verbs (note: Printf needs \n manually)
	fmt.Printf("x=%d, y=%d, f=%.2f, z=%d\n", x, y, f, z)
	// Output: x=3, y=4, f=5.00, z=5

	// Print the exact types using %T
	fmt.Printf("Types -> f: %T, z: %T\n", f, z)
	// Output: Types -> f: float64, z: uint
}

