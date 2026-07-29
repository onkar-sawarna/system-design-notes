# 5. Why do databases store data in B+ trees?

[Video](https://www.youtube.com/watch?v=09E-tVAUqQw) · Arpit Bhayani

## Remember this

> One big file of rows = slow inserts/updates/deletes (**O(n)**).  
> B+ tree = rows packed in **disk-block-sized pages**, with a short tree on top.  
> Find + range scan become **O(log n)**. Tree is usually only **3–4 levels** deep.

## Problem with a plain file

Rows sit one after another on disk.

| Action | Why it’s painful |
|--------|------------------|
| Insert in the middle | Disk can’t “push lines down” like a text editor |
| Update a longer row | Can overwrite the next row |
| Find one row | May scan the whole file |
| Delete | Often rewrite a lot of the file |

## How B+ trees help

- One node ≈ one **disk block** (often 4KB) → one read gets many rows  
- **Upper nodes** = “which way to go” (routing)  
- **Leaf nodes** = real rows, sorted by primary key  
- Leaves are **linked** → range queries walk sideways  

```
  [top: ranges]
       ↓
  leaf ↔ leaf ↔ leaf   ← real data
```

## CRUD in simple words

1. Walk down the tree to the right leaf (few disk reads)  
2. Change that page  
3. Split/fix the tree if needed, save page  

## Range queries

`id from 100 to 600`:
1. Find leaf with 100  
2. Walk linked leaves until 600  

## Bottom line

Disk is slow → we design for **few page reads**.  
B+ trees stay short and keep data sorted → fast lookup + fast ranges.
