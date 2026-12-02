package main

import (
	"fmt"
	"time"
)

func slowWork(ch chan string) {
	time.Sleep(2 * time.Second) // Simulates a 2-second API/DB call
	ch <- "Result from slowWork"
}

func main() {
	ch := make(chan string)

	fmt.Println("1. Starting goroutine...")
	go slowWork(ch) // Non-blocking! Launches slowWork and immediately goes to line 2

	fmt.Println("2. Doing other work in main while slowWork runs...")

	// BLOCKS HERE! main() freezes on this exact line for ~2 seconds
	// Execution will NOT reach line 4 until slowWork sends into 'ch'
	res := <-ch

	fmt.Println("4. Got result:", res)

	for i := 0; i < 3; i++ {
		// Iteration 0: pauses here until 1st item arrives, then prints it
		// Iteration 1: pauses here until 2nd item arrives, then prints it
		// Iteration 2: pauses here until 3rd item arrives, then prints it
		val := <-ch
		fmt.Println("Received:", val)
	}
	// This line runs ONLY AFTER all 3 items have been received!
	fmt.Println("Loop finished!")

}
