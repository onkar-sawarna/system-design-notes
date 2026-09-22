package main

import (
	"log"
	"sync"
	"time"
)

func main() {
	pool := newPool(3)
	var wg sync.WaitGroup
	for workerID := 0; workerID < 8; workerID++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for query := 0; query < 2; query++ {
				connection := pool.get()
				log.Printf("worker %d got conn %d", workerID, connection.id)
				time.Sleep(120 * time.Millisecond)
				pool.put(connection)
				log.Printf("worker %d put conn %d", workerID, connection.id)
			}
		}(workerID)
	}
	wg.Wait()
}
