# 14. Sync vs Async Communication between Microservices

[Video](https://www.youtube.com/watch?v=ewUw0sUxHI4) · ~40 min · Arpit Bhayani

## Remember this

> **Sync** = call and **wait** (REST / gRPC). Simple, real-time — but blocks, couples, can cascade-fail.  
> **Async** = send and **move on** (Kafka / SQS / RabbitMQ). Decoupled, handles spikes — but eventual consistency + harder to debug.  
> Need the answer **now**? Sync. Delay / long job / many listeners OK? Async.

## Why this matters

Example: Reaction service must tell Notification service “someone liked your post.”  
In a monolith = function call. In microservices = pick **sync or async**.

## Sync (wait for reply)

```
A → request → B
A ← response ← B   (A waits)
```

Usually: HTTP + REST / GraphQL / gRPC.

| Good | Bad |
|------|-----|
| Simple to understand | Caller is blocked |
| Real-time answer | Must size servers for peaks |
| | Cascading failures if B is slow/down |
| | Strong coupling (A needs B up) |

**Use sync when:**
- You **cannot continue** without the answer  
- You need **real-time**  
- Work is **quick** to compute  

## Async (don’t wait)

```
A → message → Broker → B
A keeps working (no wait for B)
```

Usually: message broker (RabbitMQ, SQS, Kafka, Kinesis…).

| Good | Bad |
|------|-----|
| A moves on immediately | Eventual consistency |
| Handles spikes better | Broker can be a single point of failure |
| Less need to pre-size for peaks | Harder to trace “who called whom” |
| No LB hop to reach B | |
| Better retries / failure control | |
| Truly decoupled | |

**Use async when:**
- A little **delay** is OK  
- Job is **long-running**  
- **Many services** should react to the same event  
- Failure + **retry** is acceptable  

## Quick pick

| Question | Prefer |
|----------|--------|
| Must have answer before next step? | Sync |
| Notify / email / fan-out? | Async |
| Slow report / video process? | Async |
| Login / pay / check balance now? | Sync |

## Bottom line

Wrong choice ruins UX or scale.  
**Need it now → sync. Can wait / fan-out / heavy work → async.**
