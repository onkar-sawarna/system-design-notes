# 15. Database Sharding and Partitioning

[Video](https://www.youtube.com/watch?v=wXvljefXyEo) · ~24 min · Arpit Bhayani

## Remember this

> **Partition** = split **data** into smaller pieces (logical).  
> **Shard** = **physical** DB server that holds some of those pieces.  
> Grow path: small DB → **scale up** → **read replicas** → then shard/partition when one box can’t take more writes.  
> Cross-shard joins = **pain**. Design so most queries hit **one** shard.

## The story

Start with one filing cabinet. When it’s full, buy a bigger one (scale up). When reads swamp you, photocopy the whole cabinet for helpers (read replicas). When *writes* still crush the one primary drawer, you stop copying everything and start splitting: partitions are labeled folders (logical chunks — say by user id); shards are the actual cabinets that hold some of those folders.

Route a request with a deterministic key (hash or range) so user 42 always lands on the same cabinet. Moving a hot folder to a quieter cabinet is rebalancing — your superpower.

The pain is asking “join this folder with that one on another building.” Design so almost every everyday query hits one shard.

## What this is about

One Postgres/MySQL box eventually runs out of **write** capacity or disk. **Partitioning** splits the dataset into chunks (by user_id, time, …). **Sharding** puts those chunks on **different servers**.

This video is vocabulary + when you actually need it (after vertical scale and read replicas). Indexes on partitioned data: [LSI vs GSI](../databases/03-local-vs-global-indexes.md). OpenAI delayed sharding: [case study](../case-studies/02-openai-postgres.md).

## How a DB grows (real path)

```
  1. One small server          [ DB ]
  2. Vertical scale            [ BIGGER DB ]
  3. Read replicas             [ Primary ] ──writes
                                    │
                               ┌────┼────┐
                               ▼    ▼    ▼
                             [R]  [R]  [R]   ← reads scale
  4. Writes still climb        primary hits a ceiling
  5. Shard + partition         split data across machines
```

That’s when partitioning + sharding show up.

## Partition vs Shard

Think **apartment building**: partitions are the apartments (logical chunks of data); shards are the **buildings** that hold some apartments.

| | Meaning |
|---|---------|
| **Partition** | Logical chunk of the dataset (mutually exclusive, e.g. by hash of user_id) |
| **Shard** | A real **server** that stores one or more partitions |

```
  100GB data → 5 partitions (A B C D E)

  Shard 1                Shard 2
  ┌──────────┐           ┌──────────────┐
  │  A   C   │           │  B  D  E     │
  └──────────┘           └──────────────┘
```

```
  Request for user_id=42
       │
       ▼
  hash(42) % N  →  partition P3  →  which shard owns P3?
       │
       ▼
  route to that shard only
```

**Superpower:** a hot partition can be **moved** to another shard (rebalance) without rewriting the whole world.

## How to split

| | Splits by | Typical use |
|---|-----------|-------------|
| **Horizontal** | Rows / documents | Scale OLTP; query one partition by key |
| **Vertical** | Columns / tables | Warehouse, or “payments DB vs auth DB” |

```
  Horizontal (by rows):              Vertical (by columns/tables):

  users 0–999    → shard 1           auth tables     → DB A
  users 1000–…   → shard 2           payments tables → DB B

  (same table shape,               (different tables /
   different rows)                  different concerns)
```

Split must be **deterministic** (hash or range). Random assignment kills locality.

## Four pictures (memorize)

| Sharded? | Partitioned? | What it is |
|----------|--------------|------------|
| No | No | Day-0: one DB, all data |
| No | Yes | Logical split on **one** server (two schemas on same host) |
| Yes | No | Same full data on 2 servers → classic **read replica** |
| Yes | Yes | **Different** data on different servers → scale reads **and** writes |

```
  No / No          No / Yes           Yes / No (replica)     Yes / Yes (shard)
  [ ALL ]          [ P1 | P2 ]        [ ALL ]  [ ALL ]       [ P1 ]  [ P2 ]
  one box          one box            same data twice        different data
                                      (read scale)           (write scale)
```

## Pros / cons

**Pros:** more write throughput, more storage, lose one node ≠ lose all data (still replicate each partition).

**Cons:** routing, rebalancing, replication lag, **cross-shard joins** (expensive or impossible). Design queries so they hit **one** shard.

```
  Easy:   SELECT * FROM orders WHERE user_id = 42
          → one shard

  Hard:   JOIN orders ON shard1  WITH  users ON shard2
          → app must fan-out, merge, or denormalize
```

## Bottom line

Replica = **copy** of the same data (read scale).  
Shard + partition = **different** data on different boxes (write + storage scale).  
Pick a partition key that matches how you query.
