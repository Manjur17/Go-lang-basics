package main

import (
	"fmt"
	"time"
)

func bufferedChannelExample() {
	start := time.Now()
	log := func(msg string) {
		fmt.Printf("[%4dms] %s\n", time.Since(start).Milliseconds(), msg)
	}

	// Buffer can hold 3 items
	ch := make(chan string, 3)

	// SLOW SENDER: Takes 1000ms to prepare each item, then sends into buffer
	go func() {
		for i := 1; i <= 3; i++ {
			log(fmt.Sprintf("Sender: preparing Item %d (takes 1000ms)...", i))
			time.Sleep(1000 * time.Millisecond)

			item := fmt.Sprintf("Item %d", i)
			ch <- item // NON-BLOCKING! Buffer has space (0/3 -> 1/3), doesn't wait for receiver
			log(fmt.Sprintf("Sender: dropped %s into buffer & moved on immediately!", item))
		}
		close(ch)
	}()

	// RECEIVER (on main goroutine): Waits 2500ms before reading the first item!
	log("Receiver: busy doing other work for 2500ms...")
	// time.Sleep(2500 * time.Millisecond)

	// By 2500ms, Item 1 and Item 2 are ALREADY sitting inside the buffer!
	for val := range ch {
		log("Receiver: read -> " + val)
	}

}

func main() {
	bufferedChannelExample()
	
	fmt.Println("\n---\n")

	start := time.Now()
	log := func(msg string) {
		fmt.Printf("[%4dms] %s\n", time.Since(start).Milliseconds(), msg)
	}

	// Parking lot with ONLY 2 spots
	ch := make(chan string, 2)

	// CONSUMER (Receiver): Sleeps 2 seconds BEFORE reading anything!
	go func() {
		log("Receiver: sleeping 2000ms before picking up...")
		time.Sleep(2000 * time.Millisecond)

		item := <-ch // Picks up "Car 1" -> frees 1 spot in the buffer!
		log("Receiver: picked up -> " + item)
	}()

	// PRODUCER (Sender) on main goroutine:
	log("Sender: sending Car 1...")
	ch <- "Car 1" // NON-BLOCKING (Spot 1/2 free -> drops it in & moves on immediately)
	log("Sender: Car 1 entered! (didn't wait)")

	log("Sender: sending Car 2...")
	ch <- "Car 2" // NON-BLOCKING (Spot 2/2 free -> drops it in & moves on immediately)
	log("Sender: Car 2 entered! (didn't wait)")

	log("Sender: trying to send Car 3... (buffer is FULL, will BLOCK here!)")
	ch <- "Car 3" // BLOCKS HERE! Freezes on this line for ~2000ms until Receiver reads Car 1!
	log("Sender: Car 3 finally entered! (unblocked after Receiver freed a spot)")
}