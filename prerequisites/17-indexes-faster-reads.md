# 17. How do indexes make databases read faster?

[Video](https://www.youtube.com/watch?v=3G293is403I) · Arpit Bhayani

## Remember this

> Disk reads **blocks/pages**, not single bytes.  
> No index = **full table scan** (many block reads).  
> Index = small “lookup book”: **(column value → row id)** → few block reads, then fetch only matching rows.  
> Win = **fewer disk I/Os**.

## The story

You need one name in a city phone book, but without an index the database is that friend who reads every page of the white pages until they find “age = 23.” Disk doesn’t hand you a single byte anyway — it loads whole pages (chunks of a few KB), so a full table scan means hauling almost every page off the drive.

An index is the thin alphabetical booklet at the front: value → row id. You read a couple of small index pages, then fetch only the matching data pages. Same query, far fewer trips to disk — that’s the whole win.

Writes pay a tax: every insert or update must keep those booklets honest. Index every column “just in case” and your writing hand never rests.

## What this is about

`SELECT * FROM users WHERE age = 23` without an index walks **every row**. The database still reads **whole pages** from disk (often 8 KB), not one byte.

An **index** is a smaller structure that maps `age → row location` so you read a couple of index pages, then only the data pages that match. Same B+ tree idea as [video 5](./05-why-bplus-trees.md). On partitioned tables, see [local vs global indexes](../databases/03-local-vs-global-indexes.md).

## How disk reads work

```
  You need 1 byte from a row
           │
           ▼
  Disk still loads a whole PAGE (e.g. 8 KB)
  ┌────────────────────────────────┐
  │ row │ row │ row │ … packed …   │
  └────────────────────────────────┘
```

- Smallest I/O unit ≈ a **block/page**  
- Need 1 byte → OS/DB still loads the **whole page**  
- Rows are packed inside those pages  

## Without an index (slow)

Must walk **every row** and filter → almost **every page** of the table.

```
  Table pages (no index):

  [p1][p2][p3][p4]…[p34]   ← read ALL of them
       ▲
       └── check every row: age == 23?

  Toy numbers: 100 rows × 200B, ~3 rows/page → ~34 page reads
```

## What an index is

A separate, thinner structure — like a phone book for one column:

```
  INDEX on age (small)              TABLE (big)
  ┌──────┬────────┐                 ┌─────────────────────┐
  │ age  │ row id │                 │ full user rows …    │
  ├──────┼────────┤                 └─────────────────────┘
  │  21  │  r7    │
  │  23  │  r3    │──┐
  │  23  │  r12   │──┼──► read only those table pages
  │  30  │  r9    │  │
  └──────┴────────┘  │
                     ▼
              few page reads
```

Much smaller than full rows → fits in **far fewer pages**.

Same toy: index ~800B → ~**2 pages**. Find matching ids → read **only** those data pages → e.g. **2 + 2 = 4** page reads (~**8×** fewer I/Os in the example).

```
  Query: WHERE age = 23

  1. Read index pages   (small)  → row ids r3, r12
  2. Read table pages   (only those two)
  3. Done — skipped the rest of the table
```

## Why it’s faster (one line)

**Less data to touch on disk** to answer the filter.

## Tradeoff

```
  READ path:   index helps a lot
  WRITE path:  every INSERT/UPDATE/DELETE must update indexes too

  Index every column? → writes get slow, RAM fills with indexes
```

Indexes help **reads**. Every **write** (insert/update/delete) must update indexes too → extra I/O and RAM. Don’t index every column “just in case.”

## Bottom line

Index = phone book for a column. Skip the full-table read; jump to the rows you need.
