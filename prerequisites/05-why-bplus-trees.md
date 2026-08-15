# 5. Why do databases store data in B+ trees?

[Video](https://www.youtube.com/watch?v=09E-tVAUqQw) · Arpit Bhayani

## Remember this

> One big file of rows = slow inserts/updates/deletes (**O(n)**).  
> B+ tree = rows packed in **disk-block-sized pages**, with a short tree on top.  
> Find + range scan become **O(log n)**. Tree is usually only **3–4 levels** deep.

## What this is about

Disks (and SSDs) read **blocks/pages** (often 4–8 KB), not single bytes. If you stored a table as one sequential file of rows, inserting “in the middle” means rewriting huge chunks of the file. **B+ trees** are the structure most SQL engines use for tables and indexes: fat nodes the size of a disk page, data in **linked leaves**, so point lookups and `BETWEEN` scans take a handful of I/Os even on huge tables.

Pairs with [how indexes speed reads](./17-indexes-faster-reads.md).

## Problem with a plain file

Rows sit one after another on disk.

| Action | Why it’s painful |
|--------|------------------|
| Insert in the middle | Disk can’t “push lines down” like a text editor — overwrite or rewrite |
| Update a longer row | Can clobber the next row |
| Find one row | May scan the whole file |
| Delete | Often rewrite a lot of the file |

## How B+ trees help

- One node ≈ one **disk block** → one I/O loads many keys/rows  
- **Upper nodes** = routing (“keys < 500 go left”)  
- **Leaf nodes** = real rows (or row pointers), sorted by key  
- Leaves are **linked** → range queries walk sideways without climbing the tree again  

```
  [top: ranges]
       ↓
  leaf ↔ leaf ↔ leaf   ← real data
```

High **fanout** (many children per node) → tree stays **shallow** (often 3–4 levels) even for millions of rows.

## CRUD in simple words

1. Walk down the tree to the right leaf (few page reads)  
2. Change that page  
3. Split/rebalance if the page is full, then flush  

Find / insert / update / delete ≈ **O(log n)** page touches, not O(n) file rewrites.

## Range queries

`id FROM 100 TO 600`:
1. Descend to the leaf that holds 100  
2. Follow leaf links until 600  

That’s why indexes love ranges — **sorted + linked leaves**.

## Bottom line

Disk I/O is the scarce resource. B+ trees pack by block, stay short, keep data sorted → fast lookup **and** fast ranges.
