# Redis — in-memory database

[Docs](https://redis.io/about/) · Redis

## Remember this

> Redis keeps the working set in **RAM** → typically **sub-ms**.  
> Rich types + **atomic** ops, not just string KV.  
> Persist if you need it; turn persistence off and it’s a cache.  
> Replication is **async** — last writes can vanish on failover. Don’t let money live *only* here.

## The story

Imagine a busy café. The espresso machine’s counter holds the cups you’re making *right now* — grab and go. The back pantry (Postgres, DynamoDB) holds the inventory ledger that must survive a fire.

**Redis** is that counter: data lives in **RAM** (computer memory), so “how many cookies left in this session?” answers in a blink. It’s not only sticky notes with strings — it has lists (queues), sorted sets (leaderboards), hashes (tiny profiles), and it runs one command at a time so two baristas can’t corrupt the same counter mid-pour (**atomic** = finishes as one unit).

You can optionally photocopy the counter to disk (persistence). Turn that off and it’s a pure cache — fine if a reboot empties it. Don’t store “the only copy of someone’s bank balance” only on the counter: if the primary dies before the photocopy finishes, those last scribbles can vanish.

## What this is about

Redis is an open-source **in-memory** data store. “In-memory” means the data you query lives in RAM, so reads/writes are extremely fast (often under a millisecond). People use it as a cache in front of a slower database, and also as a primary store for things that fit in memory: sessions, counters, queues, leaderboards.

It is not “just a string map.” It ships data structures (lists, sets, sorted sets, streams, …) and runs operations on them **atomically** — one command finishes before the next client’s command starts (single-threaded command execution). That is why locks and rate limits are natural here.

```
Typical placement in a stack:

  Client  →  App  →  Redis (hot, RAM)  →  Postgres / DynamoDB (truth, disk)
                      ↑
                 sub-ms cache /
                 sessions / counters
```

## Data model

| Type | Typical use |
|------|----------------|
| String | Cache blobs, counters (`INCR`) |
| Hash | Object fields (user profile snippet) |
| List | Queue, recent items |
| Set | Unique membership, tags |
| Sorted set | Leaderboards (score + member) |
| Stream | Append-only log / consumer groups |
| Bitmap / HyperLogLog / geo | Flags, unique counts, nearby search |

```
Not just key → string:

  String     "session:42" → "{…}"
  Hash       user:1 → { name, email }
  List       queue  → [jobA, jobB, …]
  Sorted set lb     → (score, player) pairs
```

Atomic examples: increment a hash field, push to a list, intersect two sets, fetch the top of a sorted set.

```
Single-threaded command loop (simplified):

  Client A: INCR views  ──┐
  Client B: GET  views  ──┼──►  Redis runs ONE at a time  →  no mid-command races
  Client C: SET  x 1    ──┘
```

## Built-in capabilities

- **Replication** — copies to replicas (async by default)  
- **Sentinel** — auto-failover if the primary dies  
- **Cluster** — shards keys across nodes (hash slots)  
- **Persistence** — RDB snapshot (periodic dump) and/or AOF (append each write). You can disable both → pure cache.  
- **TTL** — keys expire; **LRU/LFU eviction** when RAM is full  
- **Pub/Sub**, **Lua (`EVAL`)**, lightweight transactions  

```
Persistence knobs:

  RDB  = periodic snapshot of RAM → disk
  AOF  = append every write to a log

  Both off → pure cache (fine; just don't treat it as the ledger)
```

Written in ANSI C. Linux is recommended for production. Clients exist for most languages.

## Durability caveat

A write can be acknowledged **before** it is safely on disk, and replicas lag. If the primary dies, the last few writes may disappear. Treat Redis as **best-effort durable** unless you have configured persistence + wait-for-replica carefully. Orders and money still need Postgres / DynamoDB (or similar).

```
Async replication risk:

  Primary ──(lag)──► Replica
     │
     X crash
           →  last few writes may never have reached the replica
```

## License

Redis Source Available License 2.0 (RSALv2) or SSPL v1 — not classic BSD/MIT. Check before you embed it in a product.

## When to reach for it

Cache, sessions, rate limits, leaderboards, distributed locks, pub/sub, job queues.  
Not the system of record for durable financial data — put Redis **in front of** or **beside** that store.

## Bottom line

Speed from RAM + rich atomic types. Great as a hot layer. Don’t confuse “fast” with “the source of truth.”
