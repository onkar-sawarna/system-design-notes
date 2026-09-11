# How OpenAI runs ChatGPT on one Postgres primary

[Video](https://www.youtube.com/watch?v=ubpUjovBMAM) · ~14 min · Arpit Bhayani  
Based on [OpenAI’s blog](https://openai.com/index/scaling-postgresql/)

## Remember this

> **1 primary + ~50 read replicas** — not sharding first.  
> Workload is **read-heavy** → scale reads with replicas; **protect the writer**.  
> Move write-heavy / shardable work out (e.g. Cosmos DB).  
> Wins: app fixes, lazy writes, rate limits, simpler queries, PgBouncer, cache locking, hot standby.

## The story

ChatGPT’s control-plane data grew like a startup that suddenly became a city.
The textbook move is “shard Postgres” — split the notebook into many notebooks.
OpenAI mostly didn’t. They kept **one** primary writer and flooded the world with
about **fifty** read replicas — photocopiers of that notebook, closer to users.

Most traffic was reading, not writing. So they scaled the photocopiers
and guarded the single pen like treasure: fewer writes, lazier writes,
rate limits, connection pooling, don’t let a hot cache stampede the primary.
Write-heavy chunks that *wanted* sharding moved elsewhere (e.g. Cosmos).
The lesson: if your workload is read-heavy and you discipline the writer,
you can delay the pain of sharding longer than Twitter wisdom says.

## What this is about

ChatGPT’s control-plane-ish data (not the GPU inference itself) grew ~**10×** in a year. Conventional wisdom is “shard Postgres.”

OpenAI stayed on **one Azure Postgres primary** plus on the order of **~50 read replicas** worldwide, and pushed write-heavy pieces to other stores. This case study is **when not to shard yet**: read-heavy + ruthless write discipline.

## The setup

```
                    Writes only
  Apps ──────────────────────────► [ Primary ]
                                      │
                    streaming replica │
              ┌───────────┬───────────┼───────────┐
              ▼           ▼           ▼           ▼
           [Replica]  [Replica]  … (~50 geo read replicas)
              ▲           ▲
              └───────────┴── Apps send READS here
                              (millions QPS class)
```

## Why “just shard” wasn’t step one

- Scaling **reads** = add replicas (mostly a solved problem)  
- **Writes** are the bottleneck on one primary  
- Postgres **MVCC** (multi-version concurrency control): an `UPDATE` creates a **new row version** → more WAL, more vacuum, heavier reads under write storms  

```
  Read-heavy world:                 Write-heavy world:

  1 primary + many replicas         one primary melts
  (OpenAI's bet)                    → shard OR move writes out
```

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

```
  Traffic shape they want:

  Reads  ████████████████████  → replicas / cache
  Writes ██                    → primary (keep thin)
```

## Availability tricks

- **Reads on replicas** → primary down ≠ total blackout (writes fail; many reads still work)  
- **Hot standby** → idle replica ready to become the writer  
- **Workload isolation** → noisy use cases get dedicated replicas (no noisy neighbor)  

```
  Primary down:
    Writes ✗
    Reads  ✓  (stale-ish replicas still serve)
```

## Connection pooling (PgBouncer)

Postgres: **new connection ≈ new backend process** → expensive, hits `max_connections`.

```
  Thousands of app clients
           │
           ▼
      ┌──────────┐
      │ PgBouncer│  multiplexes to a few real DB connections
      └────┬─────┘
           ▼
      [ Postgres ]   (~50ms connect → ~5ms by reuse)
```

Fewer backends + faster connect (~50ms → ~5ms by reuse).

## Cache locking (anti–thundering herd)

On cache miss: **one** request refills the cache; **others wait**. Same idea as CDN origin shield — don’t stampede Postgres.

```
  Cache miss storm:

  BAD:  1000 requests → 1000 identical SELECTs on primary
  GOOD: 1 request refills cache; 999 wait, then read cache
```

## Next idea (testing): cascading replicas

You cannot hang infinite replicas off one primary (replication cost on the writer).

```
  Primary
     │
     ├── Intermediate replica ──► leaf ──► leaf ──► leaf
     │
     └── Intermediate replica ──► leaf ──► leaf
```

Multi-tier fan-out for more read capacity.

## Bottom line

User count ≠ “must shard.” **Read-heavy + write discipline + replicas + pooling + cache** can push a single Postgres primary very far. Write-heavy work → another store or sharding.
