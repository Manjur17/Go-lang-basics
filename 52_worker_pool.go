package main

import (
	"fmt"
	"sync"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs { // blocks until job available or channel closed
		result := job * job // simulate work
		fmt.Printf("Worker %d processed job %d -> %d\n", id, job, result)
		results <- result
	}
}

func main() {
	const numWorkers = 3
	const numJobs = 10

	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)
	var wg sync.WaitGroup

	// Start fixed worker pool
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	// Send all jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs) // signal workers: no more jobs

	// Wait for all workers, then close results
	go func() { 
		wg.Wait(); 
		close(results) 
	}()

	// Collect results
	for r := range results {
		fmt.Println("Result:", r)
	}
}