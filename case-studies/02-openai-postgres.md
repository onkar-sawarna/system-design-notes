# How OpenAI runs ChatGPT on one Postgres primary

[Video](https://www.youtube.com/watch?v=ubpUjovBMAM) · ~14 min · Arpit Bhayani  
Based on [OpenAI’s blog](https://openai.com/index/scaling-postgresql/)

## Remember this

> **1 primary + ~50 read replicas** — not sharding first.  
> Workload is **read-heavy** → scale reads with replicas; **protect the writer**.  
> Move write-heavy / shardable work out (e.g. Cosmos DB).  
> Wins: app fixes, lazy writes, rate limits, simpler queries, PgBouncer, cache locking, hot standby.

## The setup

```
Writes → single Azure Postgres primary
Reads  → ~50 geo read replicas  (millions QPS class)
```

Grew ~**10×** in a year and stayed on this pattern longer than people expect.

## Why “just shard” wasn’t step one

- Scaling **reads** = add replicas (mostly solved)  
- **Writes** are the hard part on one primary  
- Postgres **MVCC(multi version concurrency control)** : update = new row version → write amp + vacuum + heavier reads under write storms

So: keep Postgres for read-heavy core; migrate what must write a lot.

## Protecting the primary


| Move                | Plain words                                                             |
| ------------------- | ----------------------------------------------------------------------- |
| Offload reads       | Prefer replicas (and cache)                                             |
| Fix silly writes    | App bugs that wrote too much                                            |
| Lazy / batch writes | Don’t sync-write if it can wait                                         |
| Rate limits         | Cap write floods                                                        |
| Kill fat joins      | e.g. 12-table join → app-side multi-select (+ cache/replicas)           |
| Audit ORM SQL       | Avoid N+1; force good indexes                                           |
| No new tables       | New stuff defaults to sharded stores; migrate shardable write-heavy out |




## Availability tricks

- **Reads on replicas** → primary down ≠ total blackout (writes fail; many reads still work)  
- **Hot standby** → idle sync replica ready to take over as writer  
- **Workload isolation** → route noisy use cases to dedicated replicas (no noisy neighbor)



## Connection pooling (PgBouncer)

Postgres: **new connection ≈ new process** → expensive, connection limit bites.

```
App → PgBouncer (many clients) → few reused DB connections
```

Fewer active DB connections + faster connect (~50ms → ~5ms by reuse).

## Cache locking (anti–thundering herd)

On cache miss: **one** request refills cache; **others wait**.  
Same idea as CDN origin shield — don’t stampede Postgres.

## Next idea (testing): cascading replicas

Can’t add infinite replicas off one primary (replication cost).

```
Primary → intermediate replicas → many leaf read replicas
```

Multi-tier fan-out for more read capacity.

## Bottom line

User count ≠ “must shard.”  
**Read-heavy + ruthless write discipline + replicas/pooling/cache** can push a single Postgres primary very far. Write-heavy → different store or sharding.