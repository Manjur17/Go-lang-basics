package main

import "fmt"

// Producer sends numbers into 'out' and closes it when done
func generate(nums ...int) <-chan int {
	out := make(chan int)
	fmt.Println("Generating numbers...", nums)
	go func() {
		defer close(out) // Always close on the SENDER side
		for _, n := range nums {
			fmt.Println("Sending:", n)
			out <- n
		}
	}()
	return out
}

// Consumer reads from 'in', squares each number, and sends to 'out'
func square(in <-chan int) <-chan int {
	out := make(chan int)
	fmt.Println("Squaring numbers...", <-in)
	go func() {
		defer close(out)
		for n := range in { // Automatically loops until 'in' is closed!
			out <- n * n
		}
	}()
	return out
}

func main() {
	// Pipeline: generate -> square -> main
	nums := generate(2, 3, 4)
	fmt.Println("Pipeline started...", <-nums)
	results := square(nums)

	for res := range results {
		fmt.Println("Result:", res) // Prints 4, 9, 16 in exact pipeline order!
	}
}