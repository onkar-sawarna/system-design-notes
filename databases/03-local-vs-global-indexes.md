# Local vs Global Indexes on Partitioned Data

[Blog](https://arpitbhayani.me/blogs/how-indexes-work-on-partitioned-and-sharded-data) · Arpit Bhayani

## Remember this

> Partition key query → **one** partition (fast).  
> Query on **other** fields → need a **secondary index**.  
> **Local index** = per partition (cheap writes; fan-out on global query).  
> **Global index** = re-partition by that field (one-shot reads; writes harder / often **eventual**).

## What this is about

Once you **partition** (or shard) a table by a key (user id, movie id), lookups by that key are fast — one machine. Lookups by a **different** field (`genre = Crime`, `status = paid`) would scan **every** partition unless you add a **secondary index**.

On a partitioned store there are two index designs: **local** (each partition indexes only its own rows) and **global** (one index over the whole dataset, like a second copy of the data keyed differently). DynamoDB exposes both as LSI and GSI. This is the same idea as [indexes](../prerequisites/17-indexes-faster-reads.md) plus [sharding](../prerequisites/15-sharding-partitioning.md).

## The problem

`movies` partitioned on `id`.

| Query | Cost without a secondary index |
|-------|------|
| Get by `id` | Hit **one** partition — fast |
| All movies with `genre = Crime` | Scan **every** partition — slow |

A secondary index maps non-key attribute → record id (or the item itself).

## Local Secondary Index (LSI)

Index built **only on that partition’s data**. Knows nothing about other partitions.

| | |
|---|---|
| **Write** | Update index **locally** — no cross-partition chatter |
| **Read with partition key** | Fast (same partition holds index + row) |
| **Read only on indexed field** (e.g. all Crime) | Must **scatter-gather**: query every partition, then merge |

Best when queries look like: **partition key + secondary field**  
(e.g. partitioned by `genre`, index on `year` → “this genre in this year”).

**Orders example** (`orders` partitioned by `user_id`, index on `status`):

```
Partition A                         Partition B
user 1: paid 101, shipped 102       user 2: paid 201
user 4: paid 401                    user 3: paid 301
```

LSI on `status` is **per partition**: A knows `{paid → 101,401}`.  
`user_id=1 AND status=paid` → one partition.  
`status=paid` (everyone) → scatter-gather A **and** B.

## Global Secondary Index (GSI)

Index covers the **whole** dataset — like **re-partitioning** on the indexed attribute (e.g. by `genre` or `status`).

Same orders table, GSI on `status`:

```
GSI "paid"     → 101, 201, 301, 401
GSI "shipped"  → 102
```

`status=paid` → **one** GSI partition. Cost: flipping 101 to shipped must **move** the GSI entry (often async → briefly stale).

One-liner: **LSI** = this user’s paid orders. **GSI** = everyone’s paid orders.

| | |
|---|---|
| **Read** on that attribute | Hit **one** GSI partition — fast global lookup |
| **Write** | Must update the GSI too (maybe on another machine) |

**Write pain:**
- **Sync** update everywhere → expensive (often a distributed transaction)  
- Common in practice: **async** GSI update → **stale reads / eventual consistency** (seconds, sometimes more)

Readers of a GSI must accept “maybe slightly old.”

## Pick which?

| Need | Prefer |
|------|--------|
| Writes stay simple; queries always include partition key | **Local** |
| Query by secondary attribute alone, worldwide | **Global** (accept lag or pay for sync) |
| Design tip | Choose partition + indexes so hot queries stay **single-partition** |

## Bottom line

Partitioning speeds key lookups. Secondary indexes fix “query by other fields.”  
**Local** = cheap writes, expensive fan-out.  
**Global** = cheap global reads, painful or laggy writes.
