# Redis replication (primary → replica)

[DigitalOcean tutorial](https://www.digitalocean.com/community/tutorials/how-to-configure-redis-replication-on-ubuntu-16-04) · [Redis docs](https://redis.io/docs/latest/operate/oss_and_stack/management/replication/)

## Remember this

> One **primary** (writer) + one or more **replicas** (copies).  
> Replica follows primary with **`REPLICAOF host port`** (old name: `SLAVEOF`).  
> Sync is **async by default** — primary does not wait; failover can lose the last writes.  
> Replication ≠ automatic failover. That needs **Sentinel** or **Cluster**.

## The story

Imagine one live notebook (**primary**) where all new scribbles happen, and a photocopy machine (**replica**) that keeps receiving the latest pages. Readers can skim the copies; writers still use the live notebook. You point a replica with `REPLICAOF host port` (older name: `SLAVEOF`).

The copies are **async** by default — the notebook doesn’t wait for the photocopier. If the notebook burns before the last page was copied, that page is gone. That’s why Redis alone isn’t “set and forget HA.”

Replication gives you extra read capacity and a spare to promote. Automatic “promote the copy if the primary dies” needs **Sentinel** or **Cluster** — a separate babysitter, not replication by itself.

## What this is about

One Redis box is a single point of failure and a single read bottleneck. **Replication** keeps extra machines as near-copies of the primary so you can:

- **Scale reads** — send `GET`s to replicas  
- **Survive primary death** — promote a replica (manually, or via Sentinel)  
- **Safer persistence** — e.g. primary stays hot; a replica does the disk saves (careful setup)

```
  Clients ──writes──► [ Primary ] ──async stream──► [ Replica ]
                              │                           │
                           SETs live here            GETs ok (read-only)
```

Everyday picture: primary is the **live notebook**; each replica is a **photocopy machine** that keeps getting the latest pages. Copies lag a little. If the notebook burns before the last page was copied, that page is gone.

## How it works (under the hood)

While linked, the primary streams every change (writes, expires, evictions) to replicas.

If the link breaks:

1. **Partial resync** — replica reconnects and asks for only the missed bytes (`PSYNC` + replication ID + offset)  
2. **Full resync** — if backlog is gone: primary dumps an RDB snapshot, sends it, then catches up with buffered commands

```
  Connected:     Primary ──command stream──► Replica

  Brief blip:    Replica: "give me from offset X"  → partial catch-up

  Long outage:   Primary: RDB snapshot + buffer  → full sync → stream again
```

Important facts:

- Async by default (low latency). Optional `WAIT` asks for N replica acks — still not strong CP consistency.  
- One primary can have many replicas; replicas can chain (cascade).  
- Primary stays usable during sync (non-blocking for most of it).  
- Replicas are **read-only by default** (`replica-read-only yes`).

## Configure it (tutorial shape)

Typical DigitalOcean-style setup on two Ubuntu hosts:

**On the primary**

- Bind / firewall so the replica can reach port `6379`  
- Set `requirepass` so the open port isn’t world-writable  

**On the replica**

```
# redis.conf
replicaof <primary-ip> 6379
masterauth <primary-password>   # if primary has requirepass
```

Or live (no restart):

```
REPLICAOF <primary-ip> 6379
```

Check:

```
INFO replication
# role:master  + connected_slaves
# role:slave   + master_link_status:up
```

Promote a replica to standalone writer (manual failover):

```
REPLICAOF NO ONE
```

That stops following the old primary and keeps the data it already has. Point apps at the new writer. Point other replicas at the new primary when ready.

```
  Failover (manual):

  [ Primary ✕ ]     [ Replica ] ──REPLICAOF NO ONE──► [ New primary ]
       dead              ↑
                    apps switch writes here
```

## Durability traps

Replication alone does **not** make Redis “safe like Postgres.”

| Trap | Why it hurts |
|------|----------------|
| Async lag | Primary dies → last writes may never have reached a replica |
| Primary with **no persistence** + auto-restart | Restarts empty → replicas sync the empty set and **wipe** good data |
| Thinking replica = HA | Without Sentinel/Cluster, nobody auto-promotes |

Rule of thumb: turn persistence on when data safety matters; don’t auto-restart an empty primary into a live replica tree.

## Replication vs Sentinel vs Cluster

| Piece | Job |
|-------|-----|
| **Replication** | Copy data primary → replica |
| **Sentinel** | Watch primary; auto `REPLICAOF NO ONE` on a replica; tell clients the new address |
| **Cluster** | Shard keys across nodes + its own failover |

The Ubuntu tutorial is about **replication** — the copy pipeline. Auto HA is a separate layer.

## Bottom line

`REPLICAOF` makes a Redis box a live copy of another. Great for read scale and a warm standby. Sync is async; last writes can vanish on crash. Auto-promote needs Sentinel (or Cluster) — replication alone only copies.
