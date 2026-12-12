package main

import (
	"log"
	"sync"
	"time"
)

func main() {
	connections := newConnPool(3)
	var wg sync.WaitGroup
	for workerID := range 8 {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for range 2 {
				connection := connections.get()
				log.Printf("worker %d got conn %d", workerID, connection.id)
				time.Sleep(120 * time.Millisecond)
				connections.put(connection)
				log.Printf("worker %d put conn %d", workerID, connection.id)
			}
		}(workerID)
	}
	wg.Wait()
}

type dbConn struct {
	id int
}

type connPool struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	idle     []*dbConn
	capacity int
}

func newConnPool(size int) *connPool {
	p := &connPool{capacity: size}
	p.notEmpty = sync.NewCond(&p.mu)
	p.notFull = sync.NewCond(&p.mu)
	for id := 1; id <= size; id++ {
		p.put(&dbConn{id: id})
	}
	return p
}

func (p *connPool) get() *dbConn {
	p.mu.Lock()
	for len(p.idle) == 0 {
		p.notEmpty.Wait()
	}
	connection := p.idle[0]
	p.idle = p.idle[1:]
	p.notFull.Signal()
	p.mu.Unlock()
	return connection
}

func (p *connPool) put(connection *dbConn) {
	p.mu.Lock()
	for len(p.idle) == p.capacity {
		p.notFull.Wait()
	}
	p.idle = append(p.idle, connection)
	p.notEmpty.Signal()
	p.mu.Unlock()
}
