# 17. How do indexes make databases read faster?

[Video](https://www.youtube.com/watch?v=3G293is403I) · Arpit Bhayani

## Remember this

> Disk reads **blocks/pages**, not single bytes.  
> No index = **full table scan** (many block reads).  
> Index = small “lookup book”: **(column value → row id)** → few block reads, then fetch only matching rows.  
> Win = **fewer disk I/Os**.

## What this is about

`SELECT * FROM users WHERE age = 23` without an index walks **every row**. The database still reads **whole pages** from disk (often 8 KB), not one byte. An **index** is a smaller structure that maps `age → row location` so you read a couple of index pages, then only the data pages that match. Same B+ tree idea as [video 5](./05-why-bplus-trees.md). On partitioned tables, see [local vs global indexes](../databases/03-local-vs-global-indexes.md).

## How disk reads work

- Smallest I/O unit ≈ a **block/page**  
- Need 1 byte → OS/DB still loads the **whole page**  
- Rows are packed inside those pages  

## Without an index (slow)

Must walk **every row** and filter → almost **every page** of the table.

Toy numbers from the video: 100 rows × 200B, ~3 rows per page → ~**34 page reads** for one filter.

## What an index is

A separate, thinner structure:

| Indexed value | Pointer |
|---------------|---------|
| age | row id / page location |

Much smaller than full rows → fits in **far fewer pages**.

Same toy: index ~800B → ~**2 pages**. Find matching ids → read **only** those data pages → e.g. **2 + 2 = 4** page reads (~**8×** fewer I/Os in the example).

```
Query age=23
  → read index pages (small)
  → get row ids
  → read only those table pages
```

## Why it’s faster (one line)

**Less data to touch on disk** to answer the filter.

## Tradeoff

Indexes help **reads**. Every **write** (insert/update/delete) must update indexes too → extra I/O and RAM. Don’t index every column “just in case.”

## Bottom line

Index = phone book for a column. Skip the full-table read; jump to the rows you need.
