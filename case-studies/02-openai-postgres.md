# How OpenAI runs ChatGPT on one Postgres primary

[Video](https://www.youtube.com/watch?v=ubpUjovBMAM) · ~14 min · Arpit Bhayani  
Based on [OpenAI’s blog](https://openai.com/index/scaling-postgresql/)

## Remember this

> **1 primary + ~50 read replicas** — not sharding first.  
> Workload is **read-heavy** → scale reads with replicas; **protect the writer**.  
> Move write-heavy / shardable work out (e.g. Cosmos DB).  
> Wins: app fixes, lazy writes, rate limits, simpler queries, PgBouncer, cache locking, hot standby.

## What this is about

ChatGPT’s control-plane-ish data (not the GPU inference itself) grew ~**10×** in a year. Conventional wisdom is “shard Postgres.” OpenAI stayed on **one Azure Postgres primary** plus on the order of **~50 read replicas** worldwide, and pushed write-heavy pieces to other stores. This case study is **when not to shard yet**: read-heavy + ruthless write discipline.

## The setup

```
Writes → single Azure Postgres primary
Reads  → ~50 geo read replicas  (millions QPS class)
```

## Why “just shard” wasn’t step one

- Scaling **reads** = add replicas (mostly a solved problem)  
- **Writes** are the bottleneck on one primary  
- Postgres **MVCC** (multi-version concurrency control): an `UPDATE` creates a **new row version** → more WAL, more vacuum, heavier reads under write storms  

So: keep Postgres for the **read-heavy core**; migrate what **must** write a lot (e.g. Cosmos DB).

## Protecting the primary

| Move | Plain words |
|------|-------------|
| Offload reads | Prefer replicas and cache |
| Fix silly writes | App bugs that wrote too much |
| Lazy / batch writes | Don’t sync-write if it can wait |
| Rate limits | Cap write floods |
| Kill fat joins | e.g. 12-table join → several simpler queries + cache |
| Audit ORM SQL | Avoid N+1; force good indexes |
| No new tables | New write-heavy stuff defaults to already-sharded stores |

## Availability tricks

- **Reads on replicas** → primary down ≠ total blackout (writes fail; many reads still work)  
- **Hot standby** → idle replica ready to become the writer  
- **Workload isolation** → noisy use cases get dedicated replicas (no noisy neighbor)  

## Connection pooling (PgBouncer)

Postgres: **new connection ≈ new backend process** → expensive, hits `max_connections`.

```
App → PgBouncer (thousands of clients) → a few reused DB connections
```

Fewer backends + faster connect (~50ms → ~5ms by reuse).

## Cache locking (anti–thundering herd)

On cache miss: **one** request refills the cache; **others wait**. Same idea as CDN origin shield — don’t stampede Postgres.

## Next idea (testing): cascading replicas

You cannot hang infinite replicas off one primary (replication cost on the writer).

```
Primary → intermediate replicas → many leaf read replicas
```

Multi-tier fan-out for more read capacity.

## Bottom line

User count ≠ “must shard.” **Read-heavy + write discipline + replicas + pooling + cache** can push a single Postgres primary very far. Write-heavy work → another store or sharding.
