# 5. Why do databases store data in B+ trees?

[Video](https://www.youtube.com/watch?v=09E-tVAUqQw) · Arpit Bhayani

## Remember this

> One big file of rows = slow inserts/updates/deletes (**O(n)**).  
> B+ tree = rows packed in **disk-block-sized pages**, with a short tree on top.  
> Find + range scan become **O(log n)**. Tree is usually only **3–4 levels** deep.

## The story

Imagine a warehouse that stores every customer order as one endless roll of paper on the floor. Need to squeeze in a new order between two others? You rewrite half the roll. Looking for order #42? You walk the whole aisle.

A B+ tree is more like a phone book with fat chapter tabs — each tab is roughly one disk page (a chunk the drive loads at once). Upper pages only say “keys under 500 go left”; the real rows live in sorted leaf pages chained side by side. You hop down a short tree (often 3–4 levels), then slide along the leaves for a range like “ids 100 to 600.”

Disk hates tiny byte picks and loves whole pages. B+ trees speak that language, so lookups and ranges stay cheap even when the table is huge.

## What this is about

Disks (and SSDs) read **blocks/pages** (often 4–8 KB), not single bytes. If you stored a table as one sequential file of rows, inserting “in the middle” means rewriting huge chunks of the file.

**B+ trees** are the structure most SQL engines use for tables and indexes: fat nodes the size of a disk page, data in **linked leaves**, so point lookups and `BETWEEN` scans take a handful of I/Os even on huge tables.

Pairs with [how indexes speed reads](./17-indexes-faster-reads.md).

## Problem with a plain file

Rows sit one after another on disk — like a long sticky note with no table of contents.

```
  file:  [row1][row2][row3][row4][row5][row6]...
                    ▲
           insert here? → shove everything right = rewrite a lot
```

| Action | Why it’s painful |
|--------|------------------|
| Insert in the middle | Disk can’t “push lines down” like a text editor — overwrite or rewrite |
| Update a longer row | Can clobber the next row |
| Find one row | May scan the whole file |
| Delete | Often rewrite a lot of the file |

## How B+ trees help

Think of a **phone book with chapter tabs**, but for disk pages:

```
                    ┌─────────────────┐
                    │  Root (routing) │   ← "keys < 500 go left"
                    │  200 | 500 | 800 │
                    └────┬───┬───┬────┘
               ┌─────────┘   │   └─────────┐
               ▼             ▼             ▼
         ┌──────────┐  ┌──────────┐  ┌──────────┐
         │ Internal │  │ Internal │  │ Internal │
         └────┬─────┘  └────┬─────┘  └────┬─────┘
              ▼             ▼             ▼
         ┌────────┐    ┌────────┐    ┌────────┐
         │ Leaf   │◄──►│ Leaf   │◄──►│ Leaf   │  ← real rows (or row pointers)
         │ sorted │    │ sorted │    │ sorted │     linked left↔right
         └────────┘    └────────┘    └────────┘
```

- One node ≈ one **disk block** → one I/O loads many keys/rows  
- **Upper nodes** = routing (“keys < 500 go left”)  
- **Leaf nodes** = real rows (or row pointers), sorted by key  
- Leaves are **linked** → range queries walk sideways without climbing the tree again  

High **fanout** (many children per node) → tree stays **shallow** (often 3–4 levels) even for millions of rows.

```
  Tall skinny tree (bad)     Short fat B+ tree (good)
         *                          *
        / \                    /  / | \  \
       *   *                  *  *  *  *  *
      / \ / \                ... many keys per page ...
     ... lots of I/Os         only 3–4 hops to a leaf
```

## CRUD in simple words

1. Walk down the tree to the right leaf (few page reads)  
2. Change that page  
3. Split/rebalance if the page is full, then flush  

```
  Find key 42:

  root → "42 is between 20 and 100" → child page
       → "42 is on leaf L3"         → leaf page
       → row found                    (≈ 3–4 page reads)
```

Find / insert / update / delete ≈ **O(log n)** page touches, not O(n) file rewrites.

## Range queries

`id FROM 100 TO 600`:

```
  1. Descend to leaf that holds 100
  2. Walk leaf links → → → until 600

  [..90,100,110..] → [200,300..] → [500,600,700..]
         ▲ start                    ▲ stop
```

That’s why indexes love ranges — **sorted + linked leaves**.

## Bottom line

Disk I/O is the scarce resource. B+ trees pack by block, stay short, keep data sorted → fast lookup **and** fast ranges.
