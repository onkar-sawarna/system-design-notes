package main

type conn struct {
	id int
}

type pool struct {
	idle *queue
}

func newPool(size int) *pool {
	idle := newQueue(size)
	for id := 1; id <= size; id++ {
		idle.put(&conn{id: id})
	}
	return &pool{idle: idle}
}

func (p *pool) get() *conn { return p.idle.take() }

func (p *pool) put(connection *conn) { p.idle.put(connection) }
