# What are Embedded Databases and why do they exist?

[Video](https://www.youtube.com/watch?v=xELqRiovEcI) · ~16 min · Arpit Bhayani

## Remember this

> **Server DB** (MySQL/Postgres) = separate process + port; many apps connect over the network.  
> **Embedded DB** = library **inside your process** (often a local file/disk) — no separate server to talk to.  
> Use when data can stay **local** to that app/machine: phone, browser, local cache, high local write buffer.  
> Famous: **SQLite**, **LevelDB**, **RocksDB**. Bigger DBs (Cassandra, etc.) often use RocksDB as their storage engine.

## The story

Imagine two ways to keep notes.

**Server database** (MySQL/Postgres): a shared office filing room down the hall. Your app walks over the network, knocks on a port, and asks a separate process for files. Many coworkers can use the same room.

**Embedded database**: a notebook in *your* backpack. The library lives inside your app process (often one file on local disk). No separate server to babysit. If your app dies, that instance’s door closes with it.

Phones, browsers, local caches, and “buffer writes before shipping to the mothership” love this model. Rebuilding a solid local store yourself is hard — so we use **SQLite** (tiny SQL), **LevelDB** / **RocksDB** (fast local key-value). Cassandra and friends often hide RocksDB under the hood as their disk engine.

## What this is about

Most of us know “servered” databases: you start MySQL/Postgres/Mongo, it listens on a port, API servers connect over the network.

**Embedded databases** are different. They live **inside** your application process (or as a local file that process owns). Nothing else connects to them directly over a port — the parent app is the only door. If the app dies, that embedded store is gone with it (for that instance).

They exist because reinventing a durable local KV / tiny SQL on disk is hard. Embedded DBs nail **one niche** (local get/put, SQL-on-file, ultra-fast local writes) very well.

## Server DB vs Embedded

| | Server DB | Embedded DB |
|---|-----------|-------------|
| Process | Separate DB process | Part of **your** process |
| Access | Connect via host:port | Library / local file API |
| Scope | Shared by many services | Confined to that app/machine |
| Example | Postgres on RDS | SQLite file next to Django |

## Mental model

```
Server DB (separate roommate):

  [ App process ]  ──network──►  [ MySQL process :3306 ]
                                      └── disk

Embedded DB (lives in your apartment):

  [ Your app process ]
     ├── your code
     └── embedded DB library  ←──►  local file / disk
           ↑
      only this process talks here
```

## Why use them?

Typical need: store/retrieve data **on this machine only** — not a central remote DB.

Examples from the video:
- API server caches profiles on **local disk** (not Redis cluster) after reading from primary DB  
- High write ingest: accept writes **locally first**, another process drains to central store later  
- Unit/integration tests: one file DB, delete file = clean slate (no spin-up of MySQL)  
- Partitioned KV you build yourself: each node holds an embedded store for **its** keys → local reads, no remote hop  

```
Local write buffer pattern:

  Client writes  →  App + embedded DB (fast, local)
                         │
                         └── async drain ──► central Postgres / Kafka
```

Rule: if it’s OK that the data is **bound to this process/server**, embedded beats hacking random files yourself.

## Famous ones

| Name | Vibe |
|------|------|
| **SQLite** | SQL interface; Android apps; Django default; one `.db` file |
| **LevelDB** | Google KV store |
| **RocksDB** | Fork of LevelDB; tuned for multi-threaded / high write; used **inside** big DBs as storage layer |
| **IndexedDB** | In the **browser** — history, site storage (browser can’t talk to your remote MySQL) |
| Berkeley DB (forks) | Embedded KV with locking / ACID / even replication options |

```
Stacking: big DBs often embed a small one

  Cassandra / MySQL / … 
        └── RocksDB / InnoDB / …   ← storage engine (library-ish)
```

## Bottom line

Embedded = database as a **library**, not a **network service**.  
Pick it for local cache, mobile, browser, tests, or “this node owns these keys.”  
Don’t pick it when many machines must share one consistent store over the network — that’s what server DBs are for.
