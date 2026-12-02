package main

import (
	"fmt"
	"sync"
)

type ConcurrentMap struct {
	mu     sync.Mutex
	counts map[string]int
}

func (cm *ConcurrentMap) Increment(key string) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.counts[key]++
}

func (cm *ConcurrentMap) Get(key string) int {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	return cm.counts[key]
}

func main() {
	store := &ConcurrentMap{
		counts: make(map[string]int),
	}

	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			store.Increment("requests")
		}()
	}

	wg.Wait()
	fmt.Println("Total:", store.Get("requests"))
}