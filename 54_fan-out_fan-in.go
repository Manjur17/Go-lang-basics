package main

import (
	"fmt"
	"sync"
)

// 1. WORKER: Reads from the shared 'jobs' line, writes to its OWN private channel
func worker(jobs <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for n := range jobs {
			out <- n * n // do the work
		}
	}()
	return out
}

// 2. FAN-IN (Merge): Takes multiple separate channels and funnels them into ONE
func merge(channels ...<-chan int) <-chan int {
	var wg sync.WaitGroup
	finalOut := make(chan int)

	// Start a tiny helper for each worker's channel to forward items to finalOut
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan int) {
			defer wg.Done()
			for val := range c {
				finalOut <- val
			}
		}(ch)
	}

	// Close finalOut once all helpers finish
	go func() {
		wg.Wait()
		close(finalOut)
	}()

	return finalOut
}

func main() {
	// Create the single line of shoppers (1 to 6)
	jobs := make(chan int, 6)
	for i := 1; i <= 6; i++ {
		jobs <- i
	}
	close(jobs)

	// FAN-OUT: Open 3 workers reading from the same 'jobs' line into their own private channels
	worker1 := worker(jobs)
	worker2 := worker(jobs)
	worker3 := worker(jobs)

	// FAN-IN: Funnel all 3 workers onto one single channel for the main goroutine to read from
	finalIn := merge(worker1, worker2, worker3)

	// Pick up the finished groceries
	for result := range finalIn {
		fmt.Println("Finished:", result)
	}
}

