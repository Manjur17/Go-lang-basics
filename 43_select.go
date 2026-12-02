package main

import (
	"fmt"
	"time"
)

func defaultCase() {
	tick := time.Tick(100 * time.Millisecond) //tick is a channel that will send the time with a period of 100ms
	boom := time.After(500 * time.Millisecond) //boom is a channel that will send the time after 500ms
	for {
		select {
		case <-tick:
			fmt.Println("tick.")
		case <-boom:
			fmt.Println("BOOM!")
			return
		default:
			fmt.Println("    .")
			time.Sleep(50 * time.Millisecond)
		}
	}
}

func fibonacci(c, quit chan int) {
	x, y := 0, 1
	for {
		select{
		// `c <- x` means "send `x` to channel `c`". This will block until another 
		// goroutine is ready to receive the value from the channel.
		case c <- x:
			x, y = y, x+y
		// `case <-quit:` means "wait to receive a value from `quit`". 
		// This will block until another
		case <-quit:
			fmt.Println("quit")
			return
		}
	}
}

func main (){
	c := make(chan int)
	quit := make(chan int)

	//receiver goroutine
	go func(){
		for i := 0; i < 10; i++ {
			fmt.Println(<-c)
		}
		quit <- 0
	}()

	fibonacci(c, quit)
	fmt.Println("\n---\n")
	defaultCase()
}