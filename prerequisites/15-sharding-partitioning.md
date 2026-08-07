# 15. Database Sharding and Partitioning

[Video](https://www.youtube.com/watch?v=wXvljefXyEo) · ~24 min · Arpit Bhayani

## Remember this

> **Partition** = split **data** into smaller pieces (logical).  
> **Shard** = **physical** DB server that holds some of those pieces.  
> Grow path: small DB → **scale up** → **read replicas** → then shard/partition when one box can’t take more writes.  
> Cross-shard joins = **pain**. Design so most queries hit **one** shard.

## How a DB grows (real path)

1. One small server + MySQL/Postgres — happy at low QPS  
2. Traffic up → **vertical scale** (more CPU/RAM/disk)  
3. Reads heavy → add **read replicas** (writes → primary, reads → replicas)  
4. Writes still climb → bigger machine has a **hardware ceiling**  
5. Need **more write capacity / more storage** → split data across machines  

That’s when partitioning + sharding show up.

## Partition vs Shard (simple)

| | Meaning |
|---|---------|
| **Partition** | Split the dataset into mutually exclusive chunks (by user_id, time, …) |
| **Shard** | A real database **server** that stores one or more partitions |

```
100GB data → 5 partitions
2 shards:  [A,C] on shard1   [B,D,E] on shard2
```

Request → find partition (deterministic key) → route to the shard that owns it.

**Superpower of partitions:** a “hot” partition can be **moved** to another shard (rebalance) without rewriting the whole world.

## How to split (two kinds)

| | Splits by | Typical use |
|---|-----------|-------------|
| **Horizontal** | Rows / documents | Scale OLTP; query one partition by key |
| **Vertical** | Columns / tables | Warehouses; or “payments tables on DB1, auth on DB2” |

Split must be **deterministic** (hash/range on a key) — random assignment kills locality.

## Four pictures (memorize)

| Sharded? | Partitioned? | What it is |
|----------|--------------|------------|
| No | No | Day-0: one DB, all data |
| No | Yes | Logical split on **one** server (e.g. two MySQL databases on same host) |
| Yes | No | Same full data on 2 servers → classic **read replica** |
| Yes | Yes | Different data on different servers → scale **reads + writes** |

## Why bother (pros)

- Handle more **reads and writes** (spread load)  
- More **storage** than one disk allows  
- Better **availability** (lose one node ≠ lose everything; still replicate partitions)

## Costs (cons)

- **Ops hard** — routing, rebalancing hot partitions, replication lag  
- **Cross-shard queries / joins** — expensive or nearly impossible; avoid by design  

## Bottom line

Replica = copy of same data (read scale).  
Shard + partition = **different** data on different boxes (write + storage scale).  
Pick a partition key that matches how you query.
