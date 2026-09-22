# Simple connection pool using a bounded blocking queue

Idle conns sit in a fixed-size queue. `get` takes (waits if empty). `put` returns one (waits if full).

```
queue.go   put / take
pool.go    N conns; get / put
main.go    3 conns, 8 workers
```

```bash
cd prototypes/01-connection-pool && go run .
```
