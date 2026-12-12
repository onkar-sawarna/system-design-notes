package main

import (
	"context"
	"database/sql"
	"log"
	"sync"
	"time"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "file:pool.db?_pragma=busy_timeout(5000)")
	if err != nil {
		log.Fatal(err)
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS events (
			id      INTEGER PRIMARY KEY,
			worker  INTEGER NOT NULL,
			conn_id INTEGER NOT NULL
		)`)
	if err != nil {
		log.Fatal(err)
	}
	if _, err = db.Exec(`DELETE FROM events`); err != nil {
		log.Fatal(err)
	}

	connections := newConnPool(db, 3)
	var wg sync.WaitGroup
	for workerID := range 8 {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			for range 2 {
				connection := connections.get()
				log.Printf("worker %d got conn %d", workerID, connection.id)
				_, err := connection.conn.ExecContext(context.Background(),
					`INSERT INTO events (worker, conn_id) VALUES (?, ?)`,
					workerID, connection.id)
				if err != nil {
					log.Fatal(err)
				}
				time.Sleep(120 * time.Millisecond)
				connections.put(connection)
				log.Printf("worker %d put conn %d", workerID, connection.id)
			}
		}(workerID)
	}
	wg.Wait()

	connection := connections.get()
	rows, err := connection.conn.QueryContext(context.Background(),
		`SELECT worker, conn_id FROM events ORDER BY id`)
	if err != nil {
		log.Fatal(err)
	}
	log.Println("events")
	for rows.Next() {
		var workerID, connID int
		if err := rows.Scan(&workerID, &connID); err != nil {
			log.Fatal(err)
		}
		log.Printf("worker %d  conn %d", workerID, connID)
	}
	if err := rows.Err(); err != nil {
		log.Fatal(err)
	}
	connections.put(connection)
}

type dbConn struct {
	id   int
	conn *sql.Conn
}

type connPool struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	idle     []*dbConn
	capacity int
}

func newConnPool(db *sql.DB, size int) *connPool {
	p := &connPool{capacity: size}
	p.notEmpty = sync.NewCond(&p.mu)
	p.notFull = sync.NewCond(&p.mu)
	for id := 1; id <= size; id++ {
		conn, err := db.Conn(context.Background())
		if err != nil {
			log.Fatal(err)
		}
		if err = conn.PingContext(context.Background()); err != nil {
			log.Fatal(err)
		}
		p.put(&dbConn{id: id, conn: conn})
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
