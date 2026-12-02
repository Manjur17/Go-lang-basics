package main

import (
	"fmt"
	"time"
)

// Normal function (NO 'go' needed by caller!) that spawns its own goroutine internally
func fetchUserAsync(id int) <-chan string {
	// 1. Runs on the MAIN goroutine (normal synchronous code)
	out := make(chan string, 1) // Buffered size 1 so background goroutine never leaks even if caller forgets to read!

	// 2. THIS 'go' keyword is the ONLY thing that creates a new goroutine!
	go func() {
		time.Sleep(500 * time.Millisecond) // Slow DB/API call runs in background
		out <- fmt.Sprintf("User#%d (Alice)", id)
	}()
	
	// 3. Runs on the MAIN goroutine — returns 'out' immediately while step 2 runs in background
	return out
}

// NO 'go' keyword anywhere here -> 100% single-goroutine synchronous code!
func makeBufferedGreeting() <-chan string {
	ch := make(chan string, 1) // Must be buffered, otherwise sending here deadlocks!
	ch <- "Hello!"
	return ch
}

func main() {
	ch := makeBufferedGreeting() // Runs completely on main goroutine
	fmt.Println(<-ch)            // Prints "Hello!" on the same main goroutine
	
	// Called like a normal function — no 'go' keyword at call site!
	userCh := fetchUserAsync(42)

	fmt.Println("Doing other work while user loads...")

	// Now wait for the result when we actually need it (just like 'await')
	user := <-userCh
	fmt.Println("Loaded:", user)
}