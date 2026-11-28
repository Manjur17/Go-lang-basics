package main

import "fmt"

func main() {
	// For loop with a single condition
	for i := 0; i < 5; i++ {
		fmt.Println("Iteration:", i)
	}

	// For loop with multiple conditions
	//Why i+1, j-1 instead of i++, j--? In Go, i++ and j-- are statements, not expressions, 
	// and Go does not allow comma-separated statements in the post clause (i++, j-- is a syntax error). 
	// Parallel assignment (i, j = i+1, j-1) is the idiomatic way to update multiple variables in a for header.
	for i, j := 0, 10; i < 5 && j > 5; i, j = i+1, j-1 {
		fmt.Println("i:", i, "j:", j)
	}

	// Infinite loop with a break condition -> similar to a while loop in other languages
	count := 0
	for {
		if count >= 3 {
			break
		}
		fmt.Println("Count:", count)
		count++
	}

	// The most basic type, with a single condition.
	i := 1
	for i <= 3 {
		fmt.Println(i)
		i = i + 1
	}

	// Using continue to skip an iteration
	for i := 0; i < 5; i++ {
		if i%2 == 0 {
			continue // Skip even numbers
		}
		fmt.Println("Odd number:", i)
	}

	// Another way of accomplishing the basic "do this N times" iteration is `range` over an integer.
	for i := range 3 {
		fmt.Println("range", i)
	}

	// `for` without a condition will loop repeatedly
	// until you `break` out of the loop or `return` from
	// the enclosing function.
	for {
		fmt.Println("loop")
		break
	}

	// You can also `continue` to the next iteration of the loop.
	for n := range 6 {
		if n%2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}