# Connection pool of real SQLite connections

Eight workers share three live SQLite connections to `pool.db`. A worker borrows one with `get` and returns it with `put`. If all three are already borrowed, `get` sleeps until some `put` wakes it. The idle list never grows past 3.

```bash
cd prototypes/01-connection-pool && go run .
```

The log only ever prints conn `1`, `2`, or `3`. Then it prints the rows stored in `events`.

## What `main` does

`newConnPool` opens three connections, pings each one, and leaves them in `idle`. Then eight goroutines start. Each one does this twice:

1. `get` — take a free connection, or sleep if none is free
2. `INSERT` — store `(worker, conn_id)` while holding that connection
3. sleep 120ms — the connection stays borrowed
4. `put` — hand that same connection back

SQLite allows one writer at a time. `busy_timeout` makes the other two wait instead of failing.

`wg.Wait()` keeps `main` from exiting while the workers are still running. After they finish, one connection reads `events`. Sixteen inserts, three connection ids.

## The pool

`idle` is the list of connections nobody is using. Each entry is a `dbConn`: a number and a `*sql.Conn`. `capacity` is 3. `mu` is the lock: only one goroutine changes `idle` at a time.

`notEmpty` and `notFull` are waiting rooms tied to that same lock (`sync.NewCond(&p.mu)`).

`Wait` releases `mu`, sleeps, and takes `mu` back when another goroutine calls `Signal`. The `for` around `Wait` checks the list again after waking, because another goroutine may have taken the connection in between.

## `get`

```
lock
while idle is empty
    sleep on notEmpty
take idle[0]
shift the rest forward
signal notFull          a put waiting for a free slot can continue
unlock
return the connection
```

## `put`

```
lock
while idle already holds 3
    sleep on notFull
append the connection
signal notEmpty         wake one get that was waiting
unlock
```

`notEmpty.Signal()` wakes one sleeping `get`. One connection comes back, so one waiter proceeds.

## What you are seeing in the log

```
worker 0 got conn 1
worker 4 got conn 2
worker 7 got conn 3
worker 0 put conn 1
worker 1 got conn 1
events
worker 0  conn 1
worker 4  conn 2
```

Three workers take the three connections. The others are inside `notEmpty.Wait()` until a `put` wakes them. The `events` lines are the rows actually written to SQLite.
