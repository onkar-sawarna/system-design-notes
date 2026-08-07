# 17. How do indexes make databases read faster?

[Video](https://www.youtube.com/watch?v=3G293is403I) · Arpit Bhayani

## Remember this

> Disk reads **blocks/pages**, not single bytes.  
> No index = **full table scan** (many block reads).  
> Index = small “lookup book”: **(column value → row id)** → few block reads, then fetch only matching rows.  
> Win = **fewer disk I/Os**.

## How disk reads work

- Smallest I/O unit ≈ a **block** (often ~8KB; toy examples may use smaller)  
- Need 1 byte → OS/DB still loads the **whole block**  
- Rows live packed inside those blocks on disk  

## Without an index (slow)

Query: `users WHERE age = 23`

Must walk **every row** and filter → read almost **every block** of the table.

Toy numbers from the video/essay:
- 100 rows × 200B, ~3 rows per block → ~**34 block reads** for one filter query  

## What an index is

A separate, smaller structure: basically two columns:

| Indexed value | Pointer |
|---------------|---------|
| age | row id / location |

Much thinner than full rows → fits in **far fewer blocks**.

Same toy: index ~800B → ~**2 blocks**.  
Find matching row ids from index → read **only** those data blocks → e.g. **2 + 2 = 4** block reads (~**8×** fewer I/Os in the example).

```
Query age=23
  → read index blocks (small)
  → get row ids
  → read only those table blocks
```

(Real engines use B+ trees for indexes — see video 5 — same idea: fewer page reads.)

## Why it’s faster (one line)

**Less data to touch on disk** to answer the filter.

## Tradeoff (keep in mind)

Indexes help **reads**.  
Every **write** must update indexes too → extra work + disk. Don’t index everything blindly.

## Bottom line

Index = phone book for a column.  
Skip the whole-table read; jump to the rows you need.
