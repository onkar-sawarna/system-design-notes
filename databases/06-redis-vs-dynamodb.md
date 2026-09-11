# Redis vs DynamoDB

From [Redis about](https://redis.io/about/) and [DynamoDB intro](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html#ddb-characteristics).

## Remember this

> **Redis** = fast, mostly-ephemeral, in-memory, in *front* of things.  
> **DynamoDB** = durable system of record you *build on*.  
> Common shape: DynamoDB (truth) + Redis or DAX (hot reads).

## The story

Imagine a newsroom. The **filing cabinet in the vault** holds every article that must never disappear — that’s **DynamoDB**: durable on disk, copies in three buildings, you build the product of record on it.

The **whiteboard by the editor’s desk** holds “what’s hot this minute” — session tokens, rate-limit counters, “did we already cache this headline?” That’s **Redis**: blazing RAM, rich tools, but if someone wipes the board before you photocopy it, those scribbles are gone.

Interview trap: both say “fast NoSQL,” so people pick one. In production you often use **both**: DynamoDB for the truth, Redis (or DynamoDB’s DAX cache) in front for hot reads and locks. Speed layer vs system of record — not twins.

## What this is about

Both are NoSQL and both advertise low latency, so people mix them up in interviews. They sit in different layers of a stack. Redis is usually a **speed layer** (RAM). DynamoDB is usually a **durable table** (disk, multi-AZ). This note is the comparison so you can pick (or combine) them.

See also: [Redis](./04-redis.md), [DynamoDB](./05-dynamodb.md).

```
Common production shape:

  Client → App ─┬─► Redis / DAX     (hot reads, sessions, locks)
                └─► DynamoDB        (orders, profiles — source of truth)
```

## Side by side

| | Redis | DynamoDB |
|---|---|---|
| Where data lives | RAM (disk only if you enable persistence) | SSD, replicated across 3 AZs |
| Latency | Sub-millisecond (microseconds) | Single-digit ms (µs with DAX) |
| Durability default | Best-effort; async replica + snapshot/AOF | Write is durable on ack; 99.99% SLA |
| Data model | Lists, sets, sorted sets, streams, geo, … | Item with partition key + optional sort key |
| Secondary access | None natively (Redis Search / extra indexes) | GSI and LSI |
| Scaling | You size RAM; Cluster uses hash slots | Auto-partitioned, serverless, can scale to 0 |
| Cost driver | GB of RAM (expensive) | Requests + GB stored |
| Ops | Eviction policy, failover, memory ceiling | Almost none |

```
Where the bytes live:

  Redis:     [======= RAM =======]  (optional spill to disk)
  DynamoDB:  [SSD]──[SSD]──[SSD]    (3 AZs; ack = durable)
```

## Distinctions that matter in a design

**Durability.** Redis can acknowledge a write before it is on disk; replication is async — failover can drop the last writes. DynamoDB does not ack until the write is durable across Availability Zones. **Never let money or orders live only in Redis.**

```
  Money / orders  →  DynamoDB (or Postgres) first
  Cache of same   →  Redis / DAX in front is fine
```

**Memory is the ceiling.** Redis holds the working set in RAM. Dataset size is a budget + TTL/eviction problem. DynamoDB has no practical size limit (AWS mentions customers with tables over 200 TB).

**Concurrency.** Redis runs commands one-at-a-time on a thread → `INCR`, `SETNX`, Lua scripts are atomic for free (locks, rate limits, counters). DynamoDB uses **optimistic** concurrency: conditional writes on a version attribute, plus `TransactWriteItems` for multi-item ACID. Pessimistic locks you build yourself.

```
Redis:     CMD₁ → CMD₂ → CMD₃     (one at a time = free atomicity)

DynamoDB:  write if version == N   (optimistic; retry on conflict)
```

**Query shape.** Neither does SQL joins. Redis: you must know the **exact key**. DynamoDB: you can range-scan the sort key and add GSIs for other access paths — but you still design those up front.

## Pick

| Need | Use |
|------|-----|
| Cache, sessions, rate limit, leaderboard, pub/sub, lock | Redis |
| User profiles, orders, game state, event ledger | DynamoDB |
| Fast reads + durable truth | DynamoDB + Redis or DAX in front |

## Bottom line

Same “NoSQL + fast” marketing, different jobs. Redis is the hot cache/structure store. DynamoDB is the managed durable table.
