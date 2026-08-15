# Understanding Pessimistic Locking with Mutex

[Video](https://www.youtube.com/watch?v=4F-WiPFrPsA) · ~10 min · Arpit Bhayani

## Remember this

> `count++` is **not atomic**. Many threads → wrong final number.  
> **Pessimistic lock (mutex)** = only **one** thread enters the critical part at a time.  
> Correct, but **slower**. Keep the locked part **tiny**.

## What this is about

When two threads (or goroutines) update the **same variable**, the CPU does read → add 1 → write as **separate steps**. They can interleave and **lose an update**. A **mutex** (mutual exclusion lock) is the basic fix: only one thread may run that snippet at a time. **Pessimistic** means “assume a clash will happen, so lock **before** you touch the data” (vs optimistic: try, then retry if someone else wrote).

This is the foundation for later concurrency notes (blocking queues, etc.).

## The demo problem

1 million threads each do `count++`.  
You expect **1,000,000**. You often get less (e.g. 993k).

```
Thread A reads 41
Thread B reads 41
A writes 42
B writes 42     ← one increment vanished
```

## Fix: pessimistic locking

```
lock → count++ → unlock
```

Only one thread holds the lock. Others **wait**. After unlock, the next one enters.

In Go: `mu.Lock()` … `mu.Unlock()` around `count++`.  
Java: `synchronized` / `ReentrantLock`. Same idea everywhere.  
**Mutex** = **mut**ually **ex**clusive.

Result: count is always **1,000,000**.

## Tradeoff

| | |
|---|---|
| Win | Correct shared updates |
| Cost | Threads **queue** → less parallelism |

If you lock a **huge** function, even work that didn’t need the shared variable waits. That kills throughput.

**Golden rule:** lock only the **critical section** — the few lines that touch shared state. Unlock before slow I/O.

## Bottom line

Multi-threaded code is easy to write and hard to make **correct and fast**. Mutex is the basic tool: shared data → lock, keep the locked part short.
