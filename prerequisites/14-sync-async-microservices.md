# 14. Sync vs Async Communication between Microservices

[Video](https://www.youtube.com/watch?v=ewUw0sUxHI4) · ~40 min · Arpit Bhayani

## Remember this

> **Sync** = call and **wait** (REST / gRPC). Simple, real-time — but blocks, couples, can cascade-fail.  
> **Async** = send and **move on** (Kafka / SQS / RabbitMQ). Decoupled, handles spikes — but eventual consistency + harder to debug.  
> Need the answer **now**? Sync. Delay / long job / many listeners OK? Async.

## What this is about

In a monolith, “notify the user” is a function call. In microservices, Reaction service must tell Notification service “someone liked your post.” You pick **synchronous** (wait for HTTP/gRPC) or **asynchronous** (put a message on a broker). Wrong pick = either a slow, brittle checkout or a feed that never updates. This video is that choice.

Related: [Redis Pub/Sub](../databases/08-redis-pubsub.md) is one async fan-out tool (not durable).

## Sync (wait for reply)

```
A → request → B
A ← response ← B   (A waits)
```

Usually HTTP + REST / GraphQL / gRPC.

| Good | Bad |
|------|-----|
| Easy to reason about | Caller is **blocked** |
| Real-time answer | Must size B for **peaks** |
| | If B is slow/down, A fails too (**cascade**) |
| | Strong coupling (A needs B up) |

**Use sync when:** you **cannot continue** without the answer, you need **now**, and the work is **quick** (login, check balance, charge card).

## Async (don’t wait)

```
A → message → Broker → B
A keeps working (no wait for B)
```

Usually a message broker: RabbitMQ, SQS, Kafka, Kinesis.

| Good | Bad |
|------|-----|
| A returns immediately | **Eventual** consistency (B lags) |
| Absorbs spikes (queue grows) | Broker can be a **SPOF** if you don’t HA it |
| Retries / DLQ are natural | Harder to **trace** a user action |
| Many consumers can subscribe | Debugging “who processed this?” |
| Truly decoupled | |

**Use async when:** a little **delay** is OK, the job is **long** (video, report), **many** services should react, or failure + **retry** is the model (email, notifications).

## Quick pick

| Question | Prefer |
|----------|--------|
| Must have answer before next step? | Sync |
| Notify / email / fan-out? | Async |
| Slow report / video process? | Async |
| Login / pay / check balance now? | Sync |

## Bottom line

Need it **now** → sync. Can wait / fan-out / heavy work → async. The wrong one ruins UX **or** scale.
