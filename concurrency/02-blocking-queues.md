# What are Blocking Queues and Why We Need Them

[Blog](https://arpitbhayani.me/blogs/blocking-queues) · Arpit Bhayani

## Remember this

> Normal queue: empty → error; full → error.  
> **Blocking queue:** empty → **wait** for an item; full → **wait** for space.  
> That’s the producer–consumer glue: **backpressure** + **no busy-wait**, without hand-rolled locks.

## The story

Picture a sushi conveyor belt between the kitchen (producers) and hungry diners (consumers).
If the belt is empty and a diner grabs, a normal queue says “ERROR — nothing here.”
If the belt is packed and the kitchen adds more, a normal queue says “ERROR — no space.”

A blocking queue is politer.
Empty belt? The diner *waits* until a plate appears — no frantic spinning, no crash.
Full belt? The kitchen *waits* until someone eats — that’s backpressure: slow down instead of exploding RAM.
The lock and “wake me when ready” logic live inside `put`/`take`
(in Go: a buffered channel; in Java: `BlockingQueue`).
You get a calm pipeline instead of hand-rolled mutex nightmares.

## What this is about

A **queue** is a FIFO buffer: producers put work in; consumers take work out. A **blocking** queue is thread-safe **and** it **sleeps** instead of failing: consumers wait if it’s empty; producers wait if it’s full (when bounded).

That is the standard way to connect fast producers to slower workers without spinning on CPU or exploding RAM.

In Go this is a **buffered channel**. In Java, `BlockingQueue`. Related to [mutexes](./01-pessimistic-locking-mutex.md): the queue **hides** the lock + condition variables inside `put`/`take`.

## vs a regular queue

| | Regular | Blocking |
|--|---------|----------|
| Take from empty | null / error | sleep until something appears |
| Put into full (bounded) | error | sleep until there’s room |

```
  Regular:                         Blocking:

  take() on empty → ERROR          take() on empty → sleep 💤
  put() on full   → ERROR          put() on full   → sleep 💤
                                        until space / item
```

Two wins:
1. No **busy-wait** (looping `if empty, try again` burns CPU)  
2. Automatic **sync** between producers and consumers — you don’t write wait/notify yourself  

## Producer–consumer

Producers `put`, consumers `take`. The queue is the coordinator.

```
  Producers                      Consumers
     │                              │
     │ put                          │ take
     ▼                              ▼
  ┌────────────────────────────────────┐
  │         Blocking queue (FIFO)      │
  │   [ task ][ task ][ task ] …       │
  └────────────────────────────────────┘

  Producers faster → queue fills → producers BLOCK (backpressure)
  Consumers faster → queue empty → consumers BLOCK (no CPU spin)
```

Go: `ch <- x` blocks when the buffer is full; `<-ch` blocks when empty.

## Operation flavors

| | Blocks forever | Timeout | Don’t wait |
|--|----------------|---------|------------|
| Add | `put` | `offer(timeout)` | `tryOffer` |
| Remove | `take` | `poll(timeout)` | `tryPoll` |

Timeouts matter when you cannot stall a web request forever.

## Bounded vs unbounded

| Bounded (capacity N) | Unbounded |
|----------------------|-----------|
| Predictable memory | Can grow until RAM dies |
| Natural **backpressure** | Producers never pause |

```
  Bounded (N=3):     [a][b][c]  ← put blocks until a take frees a slot

  Unbounded:         [a][b][c][d][e]… → can eat all RAM
```

Prefer **bounded** in production. Unbuffered channel = size **0** (sender and receiver must meet).

## Where it shows up

```
  HTTP requests → [queue] → N worker threads
  Log lines     → [queue] → flush to disk
  Stage1 out    → [queue] → Stage2 in   (pipeline)
```

Worker pools (fixed N workers, shared task channel), HTTP request queues, log buffering, pipelines (stage 1 output queue → stage 2 input).

## Pitfalls

- Buffer **too large** → memory + high latency (work sits)  
- Buffer **too small** → producers always blocked  
- Never close / never send done → **goroutine/thread leak**  
- Poison pill must reach **every** consumer, or just `close` the channel  
- Watch queue **depth** in prod — growing = consumers can’t keep up  

## Prototype

[Connection pool](../prototypes/01-connection-pool/) — idle connections sit in a bounded blocking queue; `get` waits when none are free, `put` hands one back. `cd prototypes/01-connection-pool && go run .`

## Bottom line

Mutex = “one at a time.” Blocking queue = “hand work through this buffer; pause whoever is too fast.”
