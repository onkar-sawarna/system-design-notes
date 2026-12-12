# Simple connection pool using a bounded blocking queue

Eight workers share three connections. A worker borrows one with `get` and returns it with `put`. If all three are already borrowed, `get` sleeps until some `put` wakes it. The idle list never grows past 3.

```bash
cd prototypes/01-connection-pool && go run .
```

The log only ever prints conn `1`, `2`, or `3`.

## What `main` does

`newConnPool(3)` creates connections 1, 2, and 3 and leaves them in `idle`. Then eight goroutines start. Each one does this twice:

1. `get` — take a free connection, or sleep if none is free
2. sleep 120ms — stand-in for a query, so the connection stays borrowed
3. `put` — hand that same connection back

`wg.Wait()` keeps `main` from exiting while the workers are still running. The `workerID` argument gives each goroutine its own copy of the loop index, so the log line names the right worker.

```
start:  idle = [1, 2, 3]

worker gets 1     idle = [2, 3]
worker gets 2     idle = [3]
worker gets 3     idle = []          next get sleeps
worker puts 2     idle = [2]         one sleeping get wakes
```

## The pool

`idle` is the list of connections nobody is using. `capacity` is 3. `mu` is the lock: only one goroutine changes `idle` at a time.

`notEmpty` and `notFull` are waiting rooms tied to that same lock (`sync.NewCond(&p.mu)`).

`Wait` is one step that does three things: release `mu`, sleep, and when another goroutine calls `Signal`, take `mu` back before returning. The `for` around `Wait` checks the list again after waking, because another goroutine may have taken the connection in between.

`newConnPool` places connections 1, 2, and 3 into `idle` before any worker starts. After that, `idle` is `[1, 2, 3]`.

## `get`

```
lock
while idle is empty
    sleep on notEmpty          unlocked while asleep, lock held again after
take idle[0]
shift the rest forward
signal notFull                 a put waiting for a free slot can continue
unlock
return the connection
```

`notFull.Signal()` is the other half of the wait inside `put`. Taking a connection opens one slot. In this demo that wait does not happen: a worker only returns a connection it borrowed, so `put` always finds a free slot. The signal is still there so the list cannot grow past 3.

## `put`

```
lock
while idle already holds 3
    sleep on notFull
append the connection
signal notEmpty                wake one get that was waiting
unlock
```

`notEmpty.Signal()` wakes one sleeping `get`. One connection comes back, so one waiter proceeds. The other sleepers stay asleep until later `put`s.

## What you are seeing in the log

Each line is one worker borrowing or returning a connection. The id is only ever `1`, `2`, or `3`.

```
worker 0 got conn 1
worker 4 got conn 2
worker 7 got conn 3
worker 0 put conn 1
worker 1 got conn 1
```

Three workers take the three connections. The others are inside `notEmpty.Wait()` and print nothing until a `put` wakes them. About 120ms later a `put` brings an id back, and one of those workers prints `got` with that same id.
