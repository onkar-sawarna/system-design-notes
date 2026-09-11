# How many shards should I have in Elasticsearch?

[Elastic Blog](https://www.elastic.co/blog/how-many-shards-should-i-have-in-my-elasticsearch-cluster) · Christian Dahlqvist (updated Dec 2022; note on 8.3+ heap rule)

## Remember this

> A **shard** = one Lucene search engine holding a **slice** of an index. ES moves/balances **shards**, not “the whole index.”  
> Shards are **not free** — each costs heap + cluster-state overhead. Too many tiny shards = slow cluster.  
> Aim for shard size roughly **tens of GB** (often **20–40 GB** for logs/time data). Avoid huge shards (~**50 GB** often cited as a soft ceiling for recovery).  
> Prefer **time-based indices** for logs; use **rollover** / **shrink** to hit target size when volumes vary.

## The story

Imagine shipping logs as pizza. Each **shard** is one pizza box — its own mini search engine holding a slice of the index. Elasticsearch moves boxes between kitchens (nodes); it doesn’t teleport “the whole pizza” as one blob.

Too many tiny boxes? Your delivery board (cluster state + heap) drowns in stickers for empty crusts — cluster gets sluggish. One giant box the size of a door? When a kitchen burns down, copying that box takes forever (**recovery** hurt).

Sweet spot for logs is often boxes in the **tens of GB** (many teams aim ~20–40 GB). Prefer a new index per day/week (**time-based**), and use **rollover** / **shrink** so busy days don’t explode into a thousand crumb-sized shards.

## What this is about

Elasticsearch stores data in **indices**. Each index is split into one or more **shards** (plus optional **replicas**). Newcomers often create too many small shards (or a few giant ones). That feels fine at first, then the cluster gets slow, unstable, or hard to fix without heavy reindexing.

This post is practical guidance for **time-based data** (logs, security analytics): how big shards should be, why count matters, and how to manage size over time.

Related: general [sharding/partitioning](../prerequisites/15-sharding-partitioning.md).

## What is a shard?

- Unit of **distribution** across nodes  
- Internally a **Lucene** index: writes → **refresh** (new segments searchable) → **merge** (segments combine; disk I/O heavy)  
- Segments are **immutable** → updates/deletes mark old docs; space freed later via merges  

```
One index, sliced into shards (like pizza slices):

  Index "logs-2026-09"
  ┌────────┬────────┬────────┐
  │ shard0 │ shard1 │ shard2 │   ← each is its own Lucene engine
  └────────┴────────┴────────┘
       │        │        │
       v        v        v
     node A   node B   node C     ES moves shards, not "the whole index"
```

**TIP:** Very large shards hurt **recovery** after node failure (more data to copy). Soft guidance: keep shards around **≤ ~50 GB** in many setups.

```
Node dies → copy its shards elsewhere:

  tiny shards: many copies, but each is quick
  huge shard (~100GB+): one long, painful recovery
```

## Why not “as many shards as possible”?

Indices/shards cost resources:

| Cost | Why |
|------|-----|
| **Cluster state** | Mappings + shard metadata kept in memory on nodes (incl. masters). Huge # of indices/fields → slow updates, fat heap on masters. |
| **Heap per shard** | Structures for shards/segments. Overhead is **not** linear with size — **many tiny shards** = more overhead per GB of data. |

```
Overhead tax (sketch):

  1 × 30 GB shard     →  some fixed overhead
  30 × 1 GB shards    →  ~30× the fixed overhead for same data  ← painful
```

**TIPS from the post:**
- Keep average shard size from **a few GB** up to **a few tens of GB**; for time-based data often **20–40 GB**.  
- After indexing stops, **forcemerge** can shrink segment count → less overhead, better queries (expensive; do off-peak).  
- Store **similar** data in fewer indices (don’t explode indices by source if mappings stay huge).  

**Heap / shard-count rule:** Older blog said “≤ ~20 shards per GB heap” (e.g. 30 GB heap → ≤ 600 shards). **As of ES 8.3**, heap per shard dropped a lot — that rule is **deprecated**; follow current Elastic docs for 8.3+.

## Shard size vs query speed

Each query runs **one thread per shard** (shards can run in parallel).  

Lots of **tiny** shards → each shard is quick, but you queue **many** tasks → not always faster, and throughput can suffer under concurrent queries.  

```
Query fan-out:

  3 shards  →  3 parallel tasks  →  merge results
  300 shards → 300 tasks queued  →  can get slower under load
```

**Best answer:** benchmark with **realistic** data + query + indexing load.

## Managing size for time-based indices

| Approach | Idea |
|----------|------|
| **Index by retention** | Daily / weekly / monthly indices so you **delete whole indices** (cheap) instead of row-by-row deletes |
| Adjust period | Short retention / high volume → daily; lower volume / long retention → weekly/monthly to keep shards fat enough |
| **Rollover API** | New index when size/doc count/age hits a limit → more even shard sizes when volume spikes |
| **Shrink API** | After write stops, reduce primary shard count → fewer, larger shards for long-term storage |

```
Time-based + rollover:

  logs-0001 (full ~30GB) ─rollover─► logs-0002 (writing…)
         │
         └── later: shrink / forcemerge for cold storage
```

**TIP:** Prefer time-based indices for retention. Rollover when volumes are unpredictable. Shrink if you over-sharded for indexing parallelism.

## Quick checklist

1. Target shard size ~**20–40 GB** for typical log use cases (not tiny MB shards).  
2. Don’t create a new index per tiny tenant/source if it explodes shard count.  
3. Watch master heap / cluster state if you have tons of indices.  
4. Cap giant shards (~50 GB soft limit) for faster recovery.  
5. Use rollover + shrink; forcemerge read-only indices when useful.  
6. On **8.3+**, don’t rely on the old “20 shards/GB heap” rule — check current docs.

## Bottom line

**Fewer, reasonably large shards** beat a swarm of tiny ones. Size for **ops + heap + recovery**, then tune with benchmarks — not “max parallelism forever.”
