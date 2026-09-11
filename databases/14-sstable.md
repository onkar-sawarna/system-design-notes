# SSTable — Sorted String Table

[ScyllaDB glossary](https://www.scylladb.com/glossary/sstable/)  
Used by Cassandra, ScyllaDB, Bigtable, and other LSM-style stores.

## Remember this

> **SSTable** = sorted, **immutable** data file on disk (keys in order).  
> Writes go to memory (**memtable**) + append-only **commitlog**; when memory is full → **flush** to a new SSTable.  
> Never edit an SSTable — updates/deletes create newer files; **compaction** merges and drops junk.  
> Same family of ideas as [Bitcask](./12-bitcask.md) (append + compact), but keys are **sorted on disk** (LSM), not only indexed in RAM.

## The story

Imagine writing a book under a deadline. On your desk sits a scratch pad (**memtable** = editable buffer in RAM) — fast scribbles. Crash risk? You also jot every change in a sealed diary on the side (**commitlog**).

When the pad fills up, you **flush**: photocopy it into a finished chapter with pages sorted A→Z. That chapter is an **SSTable** (Sorted String Table) — once printed, you **never** erase mid-page. Alice’s address changes? Print a *newer* chapter with the update; readers check newest first.

Later, **compaction** merges several messy chapters into one clean book and drops outdated lines. Same “append then clean” family as Bitcask, but here keys are sorted on disk so range scans (“all keys from A to M”) are natural.

## What this is about (plain English)

Databases need: **fast writes** + **data that survives a crash**.

- Keep everything only in RAM → fast, but **lost** on reboot.  
- Rewrite files on every update → **slow** at scale.

**SSTables** are the durable “chapters on disk” in Cassandra/Scylla-style DBs: when a memory buffer fills up, dump it to a new sorted file and never change that file again.

```
Notebook chapters metaphor:

  Memtable  = scratch pad on your desk (fast, editable)
  Flush     = photocopy the pad into a finished chapter (sorted)
  SSTable   = that chapter — you never erase pages mid-chapter
  Update?   = write a NEWER chapter with the new value
  Compaction = rewrite several chapters into one clean book
```

## Memtable vs SSTable

| | Memtable | SSTable |
|--|----------|---------|
| Where | RAM | Disk |
| Role | Absorb new writes | Durable sorted snapshot of a flush |
| Mutable? | Yes (until flush) | **No** — immutable |

Typical write path:

```
Write → append commitlog (durability)
      → update memtable (fast)
      → later: flush memtable → new SSTable(s)
```

```
Write path (boxes):

  Client write
       │
       v
  +-------------+     crash safety
  | commitlog   | ←── append-only on disk
  +-------------+
       │
       v
  +-------------+
  |  memtable   | ←── sorted-ish buffer in RAM
  +-------------+
       │  (when full)
       v
  +-------------+
  |  SSTable    | ←── frozen, sorted file on disk
  +-------------+
```

Each SSTable usually has a **data** file + an **index** file (helps find a key quickly inside the sorted data).

```
One SSTable on disk:

  data file (keys in order):   a | b | c | d | …
  index file:                  "find key X near offset Y"
```

## Why “sorted” and “immutable”?

- **Sorted** → efficient scans / lookups within one file (and fits the **LSM-tree** design; better than B-trees for some write-heavy, huge datasets).  
- **Immutable** → no in-place update races; simple crash story; old versions cleaned by compaction.

Update `user:1`? Don’t edit the old SSTable. Flush later writes a **new** SSTable with the new value. Reads know to prefer the **newest** version.

```
Update user:1 (no in-place edit):

  SSTable-1:  user:1 → "Ada"     ← old chapter (still on disk)
  SSTable-2:  user:1 → "Ada v2"  ← newer chapter wins on read

  Read: check newest files first (or merge by timestamp)
```

## Compaction (cleanup)

Over time you get many SSTables; the same key can appear in several with different versions.

**Compaction** reads existing SSTables and writes a **new** one with only the **latest** live data (and cleans **tombstones** = delete markers). Old files are deleted afterward.

Without compaction → disk fills with outdated copies; reads may check more files.

```
Compaction:

  SSTable-A   SSTable-B   SSTable-C
      \           |           /
       \          |          /
        v         v         v
         +-----------------+
         |  new SSTable    |  ← only latest live keys
         +-----------------+
         old files deleted
```

Strategies (Scylla examples): size-tiered (STCS), time-window (TWCS), incremental (ICS, Scylla Enterprise — less free-space reserve).

## Bitcask vs SSTable (quick contrast)

```
Bitcask:   unsorted append log + phone book of ALL keys in RAM
SSTable:   sorted frozen files; can find keys without holding every key in RAM
           (index + bloom filters help skip files — see Bloom filter note)
```

## Cassandra vs Scylla (from the glossary)

| | |
|--|--|
| Format | Scylla aims to stay compatible with Cassandra SSTables (e.g. `.md`) |
| Scylla twist | More, **smaller** SSTables; **shard-per-core** so cores don’t fight over the same files |
| DataStax | Proprietary `.bti` — not freely interchangeable with OSS Cassandra/Scylla |

Google **Bigtable** also uses SSTables internally.

## Size / corruption (short)

- Initial SSTable size ≈ flushed memtable size (settings/heap matter); compression can shrink disk use.  
- Corrupt SSTable: take node offline, `sstablescrub`, repair from replicas (RF≥3), restore backup if needed.

## Bottom line

**SSTable** = frozen, sorted chunk of data on disk.  
Writes buffer in memory, then flush to new SSTables; **compaction** merges and garbage-collects. That’s the LSM write story behind Cassandra/Scylla.
