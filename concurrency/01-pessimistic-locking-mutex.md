# Understanding Pessimistic Locking with Mutex

[Video](https://www.youtube.com/watch?v=4F-WiPFrPsA) · ~10 min · Arpit Bhayani

## Remember this

> `count++` is **not atomic**. Many threads → wrong final number.  
> **Pessimistic lock (mutex)** = only **one** thread enters the critical part at a time.  
> Correct, but **slower**. Keep the locked part **tiny**.

## The demo problem

1 million threads each do `count++`.  
You expect **1,000,000**. You often get less (e.g. 993k).

Why? Two threads can read the same value, both add 1, both write — **one update is lost**.

## Fix: pessimistic locking

**Pessimistic** = “assume conflict will happen, so lock first.”

```
lock → count++ → unlock
```

Only one thread holds the lock. Others wait.  
After unlock, the next one enters.

In Go: `mu.Lock()` … `mu.Unlock()` around `count++`.  
Same idea in Java (`synchronized`), C++, etc.  
**Mutex** = **mut**ually **ex**clusive.

Result: count is always **1,000,000**.

## Tradeoff

| | |
|---|---|
| Win | Correct shared updates |
| Cost | Many threads **wait** → less parallelism |

If you lock a **huge** function, everything queues even for work that didn’t need the lock.

**Golden rule:** lock only the smallest needed piece (the critical section).

## Bottom line

Easy to write multi-threaded code. Hard to make it **correct and fast**.  
Mutex is your basic tool: use it for shared data, keep critical sections short.
