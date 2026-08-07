# Local vs Global Indexes on Partitioned Data

[Blog](https://arpitbhayani.me/blogs/how-indexes-work-on-partitioned-and-sharded-data) · Arpit Bhayani

## Remember this

> Partition key query → **one** partition (fast).  
> Query on **other** fields → need a **secondary index**.  
> **Local index** = per partition (cheap writes; fan-out on global query).  
> **Global index** = re-partition by that field (one-shot reads; writes harder / often **eventual**).

## The problem

Data split by partition key (e.g. movie `id`).

| Query | Cost |
|-------|------|
| Get by `id` | Hit **one** partition — fast |
| All movies with `genre = Crime` | Without help: scan **every** partition — slow |

So we add a **secondary index** (maps non-key attribute → record id).

## Local Secondary Index (LSI)

Index built **only on that partition’s data**. Knows nothing about other partitions.

| | |
|---|---|
| **Write** | Update index **locally** — no cross-partition chatter |
| **Read with partition key** | Fast (same partition holds index + row) |
| **Read only on indexed field** (e.g. all Crime) | Must **scatter-gather**: query every partition, then merge |

Best when queries look like: **partition key + secondary field**  
(e.g. partitioned by `genre`, index on `year` → “this genre in this year”).

## Global Secondary Index (GSI)

Index covers the **whole** dataset — like **re-partitioning** on the indexed attribute (e.g. by `genre`).

| | |
|---|---|
| **Read** on that attribute | Hit **one** GSI partition — fast global lookup |
| **Write** | Must update GSI too |

**Write pain:**
- Sync update everywhere → expensive (often distributed txn)  
- Common in practice: **async** GSI update → **stale reads / eventual consistency** (seconds to minutes lag)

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
**Global** = cheap global reads, painful/laggy writes.
