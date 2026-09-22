package main

import "sync"

type queue struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	items    []*conn
	capacity int
}

func newQueue(capacity int) *queue {
	q := &queue{capacity: capacity}
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

func (q *queue) put(connection *conn) {
	q.mu.Lock()
	for len(q.items) == q.capacity {
		q.notFull.Wait()
	}
	q.items = append(q.items, connection)
	q.notEmpty.Signal()
	q.mu.Unlock()
}

func (q *queue) take() *conn {
	q.mu.Lock()
	for len(q.items) == 0 {
		q.notEmpty.Wait()
	}
	first := q.items[0]
	rest := q.items[1:]
	q.items = rest

	q.notFull.Signal()
	q.mu.Unlock()
	return first
}
