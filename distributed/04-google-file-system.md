# The Google File System (GFS)

[Video](https://www.youtube.com/watch?v=LXhgFAZroG8) · ~76 min · Arpit Bhayani · [Paper (2003)](http://static.googleusercontent.com/media/research.google.com/en/us/archive/gfs-sosp2003.pdf)

## Remember this

> **Master** = metadata only (in memory). **Chunkservers** = data (local Linux files).  
> Files → fixed **64 MB chunks**, default **3 replicas**. Client asks master *where*; **data never flows through the master**.  
> Writes: all replicas buffer data → **primary** (lease) assigns mutation order → secondaries apply in that order.  
> Chunk *locations* are **not** on master’s disk — chunkservers report them via **heartbeats**.  
> Optimize for: huge files, appends, **bandwidth over latency**, failures as normal.

## The story

Google needed one giant filing cabinet spread across thousands of cheap machines that die often.
They split the job: a **librarian (master)** who only knows *which aisle holds which crate*,
and a fleet of **warehouses (chunkservers)** that actually store the crates as ordinary Linux files.

Files are chopped into big **64 MB chunks**, each copied about three times across warehouses.
When you want bytes, you ask the librarian for locations, then drive straight to a warehouse —
the librarian never carries the boxes. That keeps the metadata tiny enough to live in memory
(~1 GB of “where is what” for about a petabyte of data).

Writes are trickier: several copyists must apply edits in the same order.
So one warehouse holds a **lease** as primary — it assigns sequence numbers; the others follow.
If a warehouse burns down, the librarian notices via heartbeats and tells survivors to make
new copies among themselves. Failures aren’t emergencies; they’re Tuesday. Bandwidth matters
more than fancy low-latency tricks, because the workload is huge streaming files, not tiny documents.

## What this is about

GFS is Google’s **distributed file system** (2003): one logical filesystem spread across commodity machines. Not POSIX — apps use a **GFS client library**. Designed for Google’s workload (crawl/index-style multi-GB files), not millions of tiny files. Ancestor of ideas behind HDFS / cloud object stores.

Everyday picture: a **librarian (master)** who only knows which warehouse aisle holds each crate, and a fleet of **warehouses (chunkservers)** that actually store the crates. When you want a file, you ask the librarian for locations, then drive straight to the warehouses — the librarian never carries the boxes.

## Workload they optimized for

| Assumption | Meaning (plain) |
|------------|-----------------|
| Failures are normal | Thousands of disks → expect daily crashes; auto detect + heal |
| Huge files | Multi-GB; small files OK but not the focus |
| Appends > random overwrite | Streaming write / record append common |
| Large streaming + some random reads | Bandwidth matters more than latency |
| Atomic record appends | Concurrent appenders shouldn’t interleave bytes into garbage |

## Architecture

```
  ┌─────┐
  │ App │
  └──┬──┘
     │  GFS client library
     │
     │  1) "where is chunk X?"     2) read/write BYTES
     │         (metadata)                 (data path)
     ▼                                  ▲
  ┌──────────┐                          │
  │  Master  │──── locations ───────────┤
  │ metadata │                          │
  │ only     │     heartbeats ◄─────────┤
  └──────────┘                          │
                                 ┌──────┴──────┐
                                 │ Chunkservers│
                                 │ 64 MB chunks│
                                 │ as Linux    │
                                 │ files, 3×   │
                                 └─────────────┘

  Data NEVER flows through the master.
```

| Piece | Job |
|-------|-----|
| **Chunkserver** | Holds chunk bytes on local disk; serves reads/writes |
| **Master** | Metadata + placement + re-replication + leases — **never** serves file bytes |
| **GFS client** | Translates file+offset → chunk+offset; talks master then chunkservers |

**Why chunk?** Parallelism, easier allocation (find 64 MB ≠ find 5 GB contiguous), migrate/rebalance one chunk, lose a machine ≠ lose whole file, less master metadata.

**Math that makes in-memory metadata OK:** ~64 bytes meta per 64 MB chunk → **~1 GB metadata ≈ 1 PB data** (prefix-compress paths).

## Master metadata (clever split)

| Stored in memory | Also on disk (op log / checkpoint)? |
|------------------|-------------------------------------|
| File → chunk list, ACLs, namespace | **Yes** (append-only **operation log**, checkpoints as B+ tree, checksummed, replicated) |
| Chunk → which chunkservers | **No** — rebuilt from chunkservers (startup / join / heartbeat) |

```
  Master remembers:                 Master does NOT persist:
  ─────────────────                 ────────────────────────
  file → [chunk1, chunk2, …]        "chunk1 lives on CS3, CS7"
  leases, ACLs                      (chunkservers tell him via heartbeats)
```

Why skip persisting locations? Chunkserver is **source of truth** for “do I still have this chunk?” Avoids stale master maps vs deleted/corrupt local copies.

## Read flow

```
  Client                    Master              Chunkservers
    │                         │                      │
    │  file + byte range      │                      │
    │  → which chunk(s)?      │                      │
    │────────────────────────►│                      │
    │  replica IPs            │                      │
    │◄────────────────────────│                      │
    │                                                │
    │  GET bytes (direct) ──────────────────────────►│
    │◄──────────────────────── data ─────────────────│
```

1. Client: file + byte range → which **chunk(s)** + offset (fixed size makes this easy).  
2. Ask master → list of replica IPs (all of them).  
3. Read **directly** from a chunkserver; if miss/fail, try another replica.  
4. Assemble if range spans multiple chunks.  

No client file-data cache → less staleness (disk OS cache still exists).

## Write flow (primary + lease)

Goal: same **global mutation order** on every replica of a chunk — everyone applies the same edits in the same order, like one conductor for three copyists.

```
  1. Client ← master: replicas + who is PRIMARY (has lease)

  2. Client pushes DATA to ALL replicas (buffers only)
         ┌──► Primary (buffer)
         ├──► Secondary 1 (buffer)
         └──► Secondary 2 (buffer)

  3. Client → Primary: "commit"
         Primary assigns sequence #s
              │
              ├── apply locally
              └── tell secondaries: apply in THIS order

  4. Secondaries ack → Primary → Client OK
         (+ master notified for metadata / op log)
```

Lease can be **extended** while primary is healthy; if primary dies, TTL ends and master picks another. Heartbeats carry lease / health / “chunks I hold.”

## Placement, heal, hotspots

- Place replicas across **racks** for reliability + bandwidth.  
- Under-replicated (node down) → master **commands** chunkservers to copy among themselves (master doesn’t move bytes).  
- Hot chunk → **raise replication factor** so reads spread across more servers.  
- Corruption → checksums (often per 64 KB sub-block); master tells bad replica to **re-copy** from a good one.

```
  heal:  Master says "CS1, copy chunk X from CS3"
         CS1 ◄── bytes ── CS3     (master stays out of the data path)
```

## High availability notes

- Master op log / checkpoints replicated; restart remaps via **DNS** to a new master host.  
- Chunks already 3× → node loss is routine.  
- Prefer **retry** over complex failure modes; bandwidth over round-trip count.

## Bottom line

GFS = **single metadata master** + **many dumb chunkservers** + **client-driven data path**. Big chunks keep metadata tiny; leases give write order; heartbeats + re-replication make commodity failure the default design assumption.
