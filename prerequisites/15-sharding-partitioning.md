# 15. Database Sharding and Partitioning

[Video](https://www.youtube.com/watch?v=wXvljefXyEo) · ~24 min · Arpit Bhayani

## Remember this

> **Partition** = split **data** into smaller pieces (logical).  
> **Shard** = **physical** DB server that holds some of those pieces.  
> Grow path: small DB → **scale up** → **read replicas** → then shard/partition when one box can’t take more writes.  
> Cross-shard joins = **pain**. Design so most queries hit **one** shard.

## What this is about

One Postgres/MySQL box eventually runs out of **write** capacity or disk. **Partitioning** splits the dataset into chunks (by user_id, time, …). **Sharding** puts those chunks on **different servers**. This video is vocabulary + when you actually need it (after vertical scale and read replicas). Indexes on partitioned data: [LSI vs GSI](../databases/03-local-vs-global-indexes.md). OpenAI delayed sharding: [case study](../case-studies/02-openai-postgres.md).

## How a DB grows (real path)

1. One small server — fine at low QPS  
2. Traffic up → **vertical scale** (bigger CPU/RAM/disk)  
3. Reads heavy → **read replicas** (writes still hit one primary)  
4. Writes still climb → hardware **ceiling**  
5. Need more write QPS / more storage → **split data** across machines  

That’s when partitioning + sharding show up.

## Partition vs Shard

| | Meaning |
|---|---------|
| **Partition** | Logical chunk of the dataset (mutually exclusive, e.g. by hash of user_id) |
| **Shard** | A real **server** that stores one or more partitions |

```
100GB data → 5 partitions
2 shards:  [A,C] on shard1   [B,D,E] on shard2
```

Request → compute partition from a **deterministic key** → route to the shard that owns it.

**Superpower:** a hot partition can be **moved** to another shard (rebalance) without rewriting the whole world.

## How to split

| | Splits by | Typical use |
|---|-----------|-------------|
| **Horizontal** | Rows / documents | Scale OLTP; query one partition by key |
| **Vertical** | Columns / tables | Warehouse, or “payments DB vs auth DB” |

Split must be **deterministic** (hash or range). Random assignment kills locality.

## Four pictures (memorize)

| Sharded? | Partitioned? | What it is |
|----------|--------------|------------|
| No | No | Day-0: one DB, all data |
| No | Yes | Logical split on **one** server (two schemas on same host) |
| Yes | No | Same full data on 2 servers → classic **read replica** |
| Yes | Yes | **Different** data on different servers → scale reads **and** writes |

## Pros / cons

**Pros:** more write throughput, more storage, lose one node ≠ lose all data (still replicate each partition).

**Cons:** routing, rebalancing, replication lag, **cross-shard joins** (expensive or impossible). Design queries so they hit **one** shard.

## Bottom line

Replica = **copy** of the same data (read scale).  
Shard + partition = **different** data on different boxes (write + storage scale).  
Pick a partition key that matches how you query.
