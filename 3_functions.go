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

func main() {
	a := 10
	b := 5

	sum, sub := doOps(a, b) // destructuring the returned values from doOps function
	sumNamed, subNamed := doOpsWithNamedReturn(a, b) // using named return values

	fmt.Println("Sum:", sum)
	fmt.Println("Subtraction:", sub)
	fmt.Println("Sum (named):", sumNamed)
	fmt.Println("Subtraction (named):", subNamed)
}

