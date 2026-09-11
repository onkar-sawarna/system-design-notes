# Local vs Global Indexes on Partitioned Data

[Blog](https://arpitbhayani.me/blogs/how-indexes-work-on-partitioned-and-sharded-data) · Arpit Bhayani

## Remember this

> Partition key query → **one** partition (fast).  
> Query on **other** fields → need a **secondary index**.  
> **Local index** = per partition (cheap writes; fan-out on global query).  
> **Global index** = re-partition by that field (one-shot reads; writes harder / often **eventual**).

## The story

Imagine a bookstore chain. Every city store only shelves books for *that* city (partitions by store). Finding “ISBN 42” is easy — you know which store owns it.

Now a customer asks: “every Crime novel in the country?” Without a second catalog, you call **every** store and merge answers. Slow.

A **local index** is each store keeping its own “Crime” shelf list. Cheap to update when a book arrives, but a national Crime search still rings every store.

A **global index** is a national Crime catalog in a separate warehouse, sorted by genre. One phone call finds everything — but every time a book moves, you must update that warehouse too (writes get heavier; the catalog can lag).

Same idea as DynamoDB’s LSI (local) vs GSI (global): pick based on whether your rare queries are worth the write tax.

## What this is about

Once you **partition** (or shard) a table by a key (user id, movie id), lookups by that key are fast — one machine. Lookups by a **different** field (`genre = Crime`, `status = paid`) would scan **every** partition unless you add a **secondary index**.

On a partitioned store there are two index designs: **local** (each partition indexes only its own rows) and **global** (one index over the whole dataset, like a second copy of the data keyed differently). DynamoDB exposes both as LSI and GSI. This is the same idea as [indexes](../prerequisites/17-indexes-faster-reads.md) plus [sharding](../prerequisites/15-sharding-partitioning.md).

## The problem

`movies` partitioned on `id`.

```
Without a secondary index:

  Get movie by id=42     →  hit ONE partition   ✓ fast

  All movies genre=Crime →  ask EVERY partition
                            ┌─────┐ ┌─────┐ ┌─────┐
                            │ P1  │ │ P2  │ │ P3  │  ← slow scatter
                            └──┬──┘ └──┬──┘ └──┬──┘
                               └───────┴───────┘
                                     merge
```

| Query | Cost without a secondary index |
|-------|------|
| Get by `id` | Hit **one** partition — fast |
| All movies with `genre = Crime` | Scan **every** partition — slow |

A secondary index maps non-key attribute → record id (or the item itself).

## Local Secondary Index (LSI)

Index built **only on that partition’s data**. Knows nothing about other partitions — like each filing cabinet having its own mini-index of what’s inside *that* drawer.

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
+---------------------------+       +---------------------------+
| user 1: paid 101, ship 102|       | user 2: paid 201          |
| user 4: paid 401          |       | user 3: paid 301          |
| LSI status:               |       | LSI status:               |
|   paid → 101, 401         |       |   paid → 201, 301         |
+---------------------------+       +---------------------------+

user_id=1 AND status=paid  →  only Partition A          (local hit)
status=paid (everyone)    →  ask A AND B, then merge   (fan-out)
```

LSI on `status` is **per partition**: A knows `{paid → 101,401}`.  
`user_id=1 AND status=paid` → one partition.  
`status=paid` (everyone) → scatter-gather A **and** B.

## Global Secondary Index (GSI)

Index covers the **whole** dataset — like **re-partitioning** on the indexed attribute (e.g. by `genre` or `status`). Think of a second phone book sorted by status instead of user.

Same orders table, GSI on `status`:

```
Main table (by user_id)          GSI (by status)
┌─────────────┐                  ┌──────────────────────────┐
│ user 1 …    │   async/sync     │ "paid"    → 101,201,301,401 │
│ user 2 …    │ ──────────────►  │ "shipped" → 102             │
└─────────────┘                  └──────────────────────────┘

status=paid → ONE GSI partition (fast global lookup)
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

```
Write path with async GSI:

  Write to main table  →  ack to client
         │
         └──(later)──► update GSI   ← briefly stale if you read GSI now
```

Readers of a GSI must accept “maybe slightly old.”

## Pick which?

| Need | Prefer |
|------|--------|
| Writes stay simple; queries always include partition key | **Local** |
| Query by secondary attribute alone, worldwide | **Global** (accept lag or pay for sync) |
| Design tip | Choose partition + indexes so hot queries stay **single-partition** |

```
  Always query with partition key?  →  Local (LSI)
  Need "find all X worldwide"?      →  Global (GSI)
```

## Bottom line

Partitioning speeds key lookups. Secondary indexes fix “query by other fields.”  
**Local** = cheap writes, expensive fan-out.  
**Global** = cheap global reads, painful or laggy writes.
