package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

func worker(ctx context.Context, id int) {
	for {
		select {
		case <-ctx.Done():
			// Triggered immediately when cancel() is called or timeout fires!
			fmt.Printf("Worker %d stopping (%v)\n", id, ctx.Err())
			return
		default:
			fmt.Printf("Worker %d working...\n", id)
			time.Sleep(150 * time.Millisecond)
		}
	}
}

func cancelWorkers() {
	ctx, cancel := context.WithCancel(context.Background())

	// Launch 3 workers sharing the same context
	for i := 1; i <= 3; i++ {
		go worker(ctx, i)
	}

	time.Sleep(350 * time.Millisecond)
	fmt.Println("Main: cancelling all workers!")
	cancel() // Broadcasts stop signal to all 3 goroutines simultaneously

	time.Sleep(50 * time.Millisecond)
}

func reportHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context() // Tied directly to the client's HTTP connection

	select {
	case <-time.After(3 * time.Second):
		fmt.Fprintln(w, "Expensive report generated!")
	case <-ctx.Done():
		// Client disconnected early -> stop work immediately!
		fmt.Println("Client disconnected:", ctx.Err())
	}
}


// Always use an unexported custom type for context keys to prevent collisions across packages!
type ctxKey string

const userIDKey ctxKey = "userID"

func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), userIDKey, "usr_9821") // Store user ID in context for downstream handlers
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func ProfileHandler(w http.ResponseWriter, r *http.Request) {
	// Retrieve user ID from context (set by AuthMiddleware)
	if uid, ok := r.Context().Value(userIDKey).(string); ok {
		fmt.Fprintf(w, "Authenticated user: %s\n", uid)
	}
}


func fetchProfile(parentCtx context.Context, url string) (string, error) {
	// Give this specific HTTP call a strict 300ms budget
	ctx, cancel := context.WithTimeout(parentCtx, 300*time.Millisecond)
	defer cancel() // ALWAYS defer cancel() to release timer resources immediately!

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		// Returns context.DeadlineExceeded if 300ms elapsed!
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	return string(body), nil
}

func main() {
	// data, err := fetchProfile(context.Background(), "https://httpbin.org/delay/2")
	// if err != nil {
	// 	fmt.Println("Request aborted:", err) // context deadline exceeded
	// 	return
	// }
	// fmt.Println(data)

	cancelWorkers()
}
