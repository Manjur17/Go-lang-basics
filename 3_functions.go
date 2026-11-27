package main

import "fmt"

func Add(a int, b int) int {
	return a + b
}

func Subtract(a, b int) int {
	return a - b
}

func doOps(a, b int) (int, int){
	sum := Add(a, b)
	sub := Subtract(a, b)
	return sum, sub
}

func doOpsWithNamedReturn(a, b int) (sum int, sub int){
	sum = Add(a, b)
	sub = Subtract(a, b)
	return // named return values are returned automatically
}

func doOpsWithNamedReturn2(a, b int) (sum , sub int){
	sum = Add(a, b)
	sub = Subtract(a, b)
	return // named return values are returned automatically
}

// _Functions_ are central in Go. We'll learn about
// functions with a few different examples.

// Here's a function that takes two `int`s and returns
// their sum as an `int`.
func plus(a int, b int) int {

	// Go requires explicit returns, i.e. it won't
	// automatically return the value of the last
	// expression.
	return a + b
}

// When you have multiple consecutive parameters of
// the same type, you may omit the type name for the
// like-typed parameters up to the final parameter that
// declares the type.
func plusPlus(a, b, c int) int {
	return a + b + c
}

func main() {
	a := 10
	b := 5

	sum, sub := doOps(a, b) // destructuring the returned values from doOps function
	sumNamed, subNamed := doOpsWithNamedReturn(a, b) // using named return values
	
	var c int
	c = Add(a, b) // calling Add function directly

	// Call a function just as you'd expect, with
	// `name(args)`.
	res := plus(1, 2)
	fmt.Println("1+2 =", res)

	res = plusPlus(1, 2, 3) // reassigning the value of res to the result of plusPlus function
	fmt.Println("1+2+3 =", res)

	fmt.Println("Addition:", c)
	fmt.Println("Sum:", sum)
	fmt.Println("Subtraction:", sub)
	fmt.Println("Sum (named):", sumNamed)
	fmt.Println("Subtraction (named):", subNamed)
}