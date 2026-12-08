package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

type CheckoutData struct {
	User     string
	Cart     string
	Shipping string
}

func loadCheckout(parentCtx context.Context, userID string) (*CheckoutData, error) {
	// Creates a derived 'ctx' that automatically cancels if ANY g.Go() returns an error!
	g, ctx := errgroup.WithContext(parentCtx)
	var data CheckoutData

	// 1. Fetch User Profile (each goroutine writes to its OWN distinct struct field -> no Mutex needed!)
	g.Go(func() error {
		select {
		case <-time.After(100 * time.Millisecond):
			data.User = "Alice"
			return nil
		case <-ctx.Done():
			return ctx.Err()
		}
	})

	// 2. Fetch Cart (Fails fast after 50ms!)
	g.Go(func() error {
		time.Sleep(50 * time.Millisecond)
		return errors.New("cart service unavailable (503)")
	})

	// 3. Fetch Shipping Rates (Slow 2s call -> aborts early at 50ms when Cart fails!)
	g.Go(func() error {
		select {
		case <-time.After(2 * time.Second):
			data.Shipping = "$5.00 Standard"
			return nil
		case <-ctx.Done():
			fmt.Println("Shipping fetch aborted early because a sibling failed!")
			return ctx.Err()
		}
	})

	// Blocks until all 3 goroutines return, then returns the FIRST non-nil error
	if err := g.Wait(); err != nil {
		return nil, err
	}
	return &data, nil
}

func processBatch(ctx context.Context, urls []string) error {
	g, ctx := errgroup.WithContext(ctx)

	// At most 5 goroutines will execute concurrently!
	g.SetLimit(5)

	results := make([]string, len(urls)) // Pre-allocated slice: each index 'i' is owned by one goroutine

	for i, url := range urls {
		// Note: In Go 1.22+, loop variables 'i' and 'url' are safely scoped per iteration!
		// When 5 goroutines are already active, g.Go() blocks here until one finishes.
		g.Go(func() error {
			if ctx.Err() != nil {
				return ctx.Err() // Skip remaining work if an earlier item failed
			}

			// Simulate HTTP download
			time.Sleep(100 * time.Millisecond)
			results[i] = "Downloaded: " + url
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return err
	}

	fmt.Printf("Successfully processed %d URLs\n", len(results))
	return nil
}

func main() {
	start := time.Now()
	_, err := loadCheckout(context.Background(), "usr_123")
	fmt.Printf("Finished in %dms with error: %v\n", time.Since(start).Milliseconds(), err)

	urls := make([]string, 20)
	for i := range urls {
		urls[i] = fmt.Sprintf("https://example.com/img_%d.png", i)
	}

	_ = processBatch(context.Background(), urls)
	// 20 URLs / 5 concurrent workers * 100ms = ~400ms total!
	fmt.Printf("Total elapsed: %dms\n", time.Since(start).Milliseconds())
}

