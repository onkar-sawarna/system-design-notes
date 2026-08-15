# Redis vs DynamoDB

From [Redis about](https://redis.io/about/) and [DynamoDB intro](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html#ddb-characteristics).

## Remember this

> **Redis** = fast, mostly-ephemeral, in-memory, in *front* of things.  
> **DynamoDB** = durable system of record you *build on*.  
> Common shape: DynamoDB (truth) + Redis or DAX (hot reads).

## What this is about

Both are NoSQL and both advertise low latency, so people mix them up in interviews. They sit in different layers of a stack. Redis is usually a **speed layer** (RAM). DynamoDB is usually a **durable table** (disk, multi-AZ). This note is the comparison so you can pick (or combine) them.

See also: [Redis](./04-redis.md), [DynamoDB](./05-dynamodb.md).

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

## Distinctions that matter in a design

**Durability.** Redis can acknowledge a write before it is on disk; replication is async — failover can drop the last writes. DynamoDB does not ack until the write is durable across Availability Zones. **Never let money or orders live only in Redis.**

**Memory is the ceiling.** Redis holds the working set in RAM. Dataset size is a budget + TTL/eviction problem. DynamoDB has no practical size limit (AWS mentions customers with tables over 200 TB).

**Concurrency.** Redis runs commands one-at-a-time on a thread → `INCR`, `SETNX`, Lua scripts are atomic for free (locks, rate limits, counters). DynamoDB uses **optimistic** concurrency: conditional writes on a version attribute, plus `TransactWriteItems` for multi-item ACID. Pessimistic locks you build yourself.

**Query shape.** Neither does SQL joins. Redis: you must know the **exact key**. DynamoDB: you can range-scan the sort key and add GSIs for other access paths — but you still design those up front.

## Pick

| Need | Use |
|------|-----|
| Cache, sessions, rate limit, leaderboard, pub/sub, lock | Redis |
| User profiles, orders, game state, event ledger | DynamoDB |
| Fast reads + durable truth | DynamoDB + Redis or DAX in front |

## Bottom line

Same “NoSQL + fast” marketing, different jobs. Redis is the hot cache/structure store. DynamoDB is the managed durable table.
