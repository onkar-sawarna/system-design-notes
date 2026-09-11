# Bitcask — log-structured KV store

[Blog](https://arpitbhayani.me/blogs/bitcask) · Arpit Bhayani  
Paper idea: *Log-Structured Hash Table for Fast Key/Value Data*. Used as Riak’s per-node storage.

## Remember this

> Writes go **only to the end** of a file (append-only log).  
> An in-memory map (**KeyDir**) stores `key → file + offset`.  
> Read = one hash lookup + **one disk read**. Write = one append + update KeyDir.  
> Limit: **all keys must fit in RAM**. Old values cleaned by **merge/compaction**.

## The story

Imagine a notebook where you **never erase the middle** — you only write new lines at the bottom. Alice’s address changes? You don’t white-out the old line; you scribble a fresher one at the end. Disks love that pattern (sequential appends are fast).

In your pocket you keep a **phone book** (**KeyDir** = in-memory map): “Alice → page 3, line 12.” To find Alice you look up the phone book, flip to that spot, one disk read. Done.

That’s **Bitcask**: append-only log on disk + hash map of keys in RAM. Super fast gets and puts — but every key’s address must fit in memory. Old leftover lines get cleaned later by **merge/compaction** (rewrite and drop junk), like photocopying only the latest address for each person into a fresh notebook.

## What this is about (plain English)

A **key-value store**: `put(key, value)`, `get(key)`, `delete(key)`.

Bitcask is an **embedded** engine (library + files on disk) — see [embedded DBs](./11-embedded-databases.md). Weird-sounding design: don’t update values in place. **Always append** a new record to a log. Keep a phone book in memory that says where the latest value lives.

That’s why it’s fast: disks love sequential writes; reads jump straight to the right byte.

```
Notebook metaphor:

  Disk  = a notebook you only WRITE at the bottom of the page
          (never erase middle lines — just add a newer note)

  KeyDir = a phone book in RAM:
           "Alice → page 3, line 12"
           "Bob   → page 7, line 2"

  Get Alice = open phone book → flip to that page/line → one read
```

## Two pieces

### 1. Datafiles (on disk)
Append-only log files. **One** is active (writable). Older files are closed → **immutable**, read-only.

```
Disk files (append-only):

  data-001.log  [========]  closed (immutable)
  data-002.log  [========]  closed (immutable)
  data-003.log  [====……]  ← ACTIVE (new writes go here only)
                     ↑
                 append tip
```

Each record roughly:

```
crc | timestamp | key_size | value_size | key | value
```

When the active file grows past a size limit → close it, open a new active file.

### 2. KeyDir (in RAM)
Hash table — the phone book:

```
key → { file_id, offset, timestamp, … }
```

Points at the **latest** log entry for that key.

```
KeyDir (RAM)                      Datafile (disk)
┌─────────────────────┐           ┌──────────────────────────┐
│ alice → f3 @ 1024   │ ───────►  │ … alice = "A" …          │
│ bob   → f3 @ 2048   │ ───────►  │ … bob   = "B" …          │
└─────────────────────┘           └──────────────────────────┘
     phone book                         notebook pages
```

## Operations

| Op | What happens |
|----|----------------|
| **Put** (new) | Append to active file → insert KeyDir entry. Atomic: both or neither. **No seek** on write. |
| **Update** | Same as put (append new value) → **update** KeyDir to new offset. Old bytes left dangling. |
| **Delete** | Append a **tombstone** value + remove key from KeyDir. Old bytes dangling. |
| **Get** | KeyDir → file + offset → **one** disk read → check CRC → return value. |

```
Write path:

  Put("alice", "v2")
       │
       ├─► append record to end of active log
       └─► KeyDir["alice"] = new file + offset

  Old "v1" bytes still on disk (garbage until merge)

Update in place?  NO.
Always: Write → append to log → update KeyDir in RAM
```

```
Read path:

  Get("alice")
       │
       ├─► KeyDir lookup (RAM, O(1))
       └─► one positioned disk read at that offset
```

## Merge & compaction
Updates/deletes leave garbage (old versions). Periodically scan immutable files and write new merged files with only **live latest** values. Then update KeyDir to the new offsets. Same idea as LSM compaction.

```
Before merge (junk left behind):

  log:  alice=v1  bob=B  alice=v2  [tombstone bob] …
         ↑garbage          ↑live         ↑delete

After merge:

  new log:  alice=v2
  KeyDir updated to new offsets; old files deleted
```

## Fast boot after crash
Rebuilding KeyDir by scanning every value would be slow. Each datafile has a small **hint file**: keys + meta **without** values. Boot reads hints → rebuild KeyDir quickly. Compaction also helps (less junk to scan).

```
Crash recovery:

  hint files (keys + offsets, no values)
        │
        v
  rebuild KeyDir in RAM  ← much faster than scanning full values
```

## Strengths / weaknesses

| Strengths | Weaknesses |
|-----------|------------|
| Low latency R/W | **All keys in memory** (RAM bounds key count) |
| High write throughput (append-only) | Huge keyspace → shard / multiple Bitcask instances |
| One disk seek (really: one positioned read) per get | |
| Easy backup: copy the directory | |
| Crash recovery bounded / predictable | |

```
Hard limit:

  Every key must fit in the KeyDir (RAM)
  Too many keys? → shard across Bitcask instances
```

## Bottom line

Bitcask = **append-only log + in-memory key index**. Stupidly simple, very fast, until your **keys** outgrow RAM — then shard.
