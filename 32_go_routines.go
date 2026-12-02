package main

import (
	"fmt"
	"time"
)

func say(s string){
	for i := 0; i < 5; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}

func main() {
	go say("world") // Start a new goroutine, but this one will not block the execution of the next line
	//order of execution is not guaranteed, so "hello" may be printed before "world"
	//main goroutine spawns a new goroutine to run the `say` function, 
	// which prints "world" five times with a 100 millisecond pause between each print. 
	// The main goroutine continues to execute and calls `say("hello")`, which prints "hello" 
	// five times. Since the two goroutines run concurrently, the output may interleave, 
	// and the order of "hello" and "world" prints is not guaranteed.
	say("hello")
	// The program will exit after the main function completes,
	// which may happen before the "world" goroutine has finished executing.
	//so we may not see all the "world" prints in the output.
	//it may be aborted before the "world" goroutine has finished executing.


	// Suppose we have a function call `f(s)`. Here's how
	// we'd call that in the usual way, running it
	// synchronously.
	f("direct")

	// You can also start a goroutine for an anonymous
	// function call.
	go func(msg string) {
		fmt.Println(msg)
	}("going")

	// Our two function calls are running asynchronously in
	// separate goroutines now. Wait for them to finish
	// (for a more robust approach, use a [WaitGroup](waitgroups)).
	time.Sleep(time.Second)
	fmt.Println("done")
}