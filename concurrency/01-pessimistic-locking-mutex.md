# Understanding Pessimistic Locking with Mutex

[Video](https://www.youtube.com/watch?v=4F-WiPFrPsA) · ~10 min · Arpit Bhayani

## Remember this

> `count++` is **not atomic**. Many threads → wrong final number.  
> **Pessimistic lock (mutex)** = only **one** thread enters the critical part at a time.  
> Correct, but **slower**. Keep the locked part **tiny**.

## The story

Two people share one kitchen notepad for a grocery count.
Both read “41 eggs,” both add one, both write “42.”
One egg vanished from the tally — both thought they were being helpful.

`count++` on a computer is the same: read, add, write as separate steps.
Threads interleave; updates disappear.

A mutex is the bathroom lock on that notepad.
Only one person may enter the “update eggs” moment at a time.
Everyone else waits in the hallway. The final number is correct —
but if you lock the whole kitchen while you make toast, the line gets long.
Pessimistic means: assume a clash *will* happen, so lock *before* you touch the shared thing.
Keep the locked snippet tiny so the hallway doesn’t become a traffic jam.

## What this is about

When two threads (or goroutines) update the **same variable**, the CPU does read → add 1 → write as **separate steps**. They can interleave and **lose an update**.

A **mutex** (mutual exclusion lock) is the basic fix: only one thread may run that snippet at a time. **Pessimistic** means “assume a clash will happen, so lock **before** you touch the data” (vs optimistic: try, then retry if someone else wrote).

This is the foundation for later concurrency notes (blocking queues, etc.).

## The demo problem

1 million threads each do `count++`.  
You expect **1,000,000**. You often get less (e.g. 993k).

```
  Time →

  Thread A:  read 41 ──────── add ── write 42
  Thread B:       read 41 ──────── add ── write 42
                       ▲                      ▲
                       └── both saw 41        └── one increment vanished
                                                  (count should be 43)
```

## Fix: pessimistic locking

```
  lock  →  count++  →  unlock
    │                      │
    │   only ONE holder    │
    │   others WAIT here   │
```

```
  Thread A:  [LOCK] read 41 → write 42 [UNLOCK]
  Thread B:           (waiting)…………… [LOCK] read 42 → write 43 [UNLOCK]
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

```
  BAD:  lock entire huge function
        (even unrelated work waits)

  GOOD: lock only the few lines that touch shared state
        unlock BEFORE slow I/O / network
```

If you lock a **huge** function, even work that didn’t need the shared variable waits. That kills throughput.

**Golden rule:** lock only the **critical section** — the few lines that touch shared state. Unlock before slow I/O.

## Bottom line

Multi-threaded code is easy to write and hard to make **correct and fast**. Mutex is the basic tool: shared data → lock, keep the locked part short.
