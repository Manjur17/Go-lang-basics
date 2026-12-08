package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type Job struct {
	ID  int
	URL string
}

type Result struct {
	JobID    int
	WorkerID int
	Output   string
	Err      error
}

// worker pulls tasks from 'jobs' until 'jobs' is closed OR 'ctx' is cancelled.
func worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			// Abort immediately if the overall operation timed out or was cancelled
			return
		case job, ok := <-jobs:
			if !ok {
				// 'jobs' channel was closed and drained -> worker exits cleanly
				return
			}

			// Simulate variable I/O work (50ms - 150ms)
			time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)

			res := Result{
				JobID:    job.ID,
				WorkerID: id,
				Output:   fmt.Sprintf("200 OK from %s", job.URL),
			}

			// Always select on ctx.Done() when sending results so a worker never deadlocks
			// if the consumer stops reading early!
			select {
			case results <- res:
			case <-ctx.Done():
				return
			}
		}
	}
}

func main() {
	const (
		numWorkers = 3
		numJobs    = 10
	)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	var wg sync.WaitGroup

	// 1. Start fixed pool of 3 workers
	for w := 1; w <= numWorkers; w++ {
		wg.Add(1)
		go worker(ctx, w, jobs, results, &wg)
	}

	// 2. Producer: enqueue 10 jobs and close 'jobs' channel
	go func() {
		for j := 1; j <= numJobs; j++ {
			jobs <- Job{
				ID:  j,
				URL: fmt.Sprintf("https://api.example.com/item/%d", j),
			}
		}
		close(jobs) // Signals workers: "no more jobs coming"
	}()

	// 3. Closer: wait for all 3 workers to finish, then close 'results'
	go func() {
		wg.Wait()
		close(results)
	}()

	// 4. Collect all results on main goroutine until 'results' is closed
	for res := range results {
		fmt.Printf("[Worker %d] Job #%02d -> %s\n", res.WorkerID, res.JobID, res.Output)
	}

	fmt.Println("All jobs processed cleanly!")
}

