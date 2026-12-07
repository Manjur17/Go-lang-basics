package main

import (
	"fmt"
	"sync"
	"errors"
)

func RecoverMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("PANIC: %v\n%s", err, debug.Stack())
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}


// SafeGo runs any function in a goroutine and catches panics before they crash the server
func SafeGo(wg *sync.WaitGroup, fn func()) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer func() {
			if r := recover(); r != nil {
				fmt.Printf("[RECOVERED] Background worker panicked: %v\n", r)
			}
		}()
		fn()
	}()
}

func parsePayload(data string) (result string, err error) {
	defer func() {
		if r := recover(); r != nil {
			// Assign to the named return 'err' so the caller receives a normal error!
			err = fmt.Errorf("parser crashed: %v", r)
		}
	}()

	if data == "" {
		panic("empty payload")
	}
	return "Parsed: " + data, nil
}

func main() {
	var wg sync.WaitGroup

	// Worker 1: Panics (e.g., nil pointer or divide by zero)
	SafeGo(&wg, func() {
		fmt.Println("Worker 1: starting...")
		panic("unexpected nil config!")
	})

	// Worker 2: Keeps running completely unaffected!
	SafeGo(&wg, func() {
		fmt.Println("Worker 2: completed successfully!")
	})

	wg.Wait()
	fmt.Println("Main: server stayed alive!")


	res, err := parsePayload("")
	if err != nil {
		fmt.Println("Handled gracefully as error:", err)
		return
	}
	fmt.Println(res)
}
