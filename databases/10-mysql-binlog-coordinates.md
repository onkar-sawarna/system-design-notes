# Obtaining MySQL source binlog coordinates

[Docs](https://dev.mysql.com/doc/refman/8.0/en/replication-howto-masterstatus.html) · MySQL 8.0

## Remember this

> Replica must start at a **point in the source binlog**: `(File, Position)`.  
> Freeze writes → `SHOW MASTER STATUS` → copy those coords (and usually a snapshot).  
> Don’t close the session that holds `FLUSH TABLES WITH READ LOCK` or the lock drops.

## The story

Imagine the primary database is a diary of every committed change (**binlog** = binary log, that ordered diary). A new **replica** (read-only copy) needs a bookmark: “start reading at *this* notebook file, *this* page number.” Those two numbers are **binlog coordinates** `(File, Position)`.

If you photocopy the diary while people keep writing, then glance at the bookmark a second later, the photocopy and the bookmark disagree — the replica skips pages or reads twice.

So you freeze writers (`FLUSH TABLES WITH READ LOCK`), read the bookmark, take the snapshot, then unlock. Keep that MySQL session open the whole time — closing the window drops the lock like unlocking the diary mid-copy.

## What this is about

MySQL **replication** means a **replica** (read copy) replays the **source**’s **binary log** — an ordered stream of committed changes. To attach a new replica you must tell it: “start reading at **this file**, **this byte offset**.” Those two numbers are the **binlog coordinates**. If they don’t match the data you copied onto the replica, you skip events or apply them twice.

This doc is the official “how to read that bookmark safely” while you also snapshot the data.

```
Binlog = ordered diary of committed changes:

  mysql-bin.000003
  |----|----|----|----|----|----►
  0    73   …              (byte offsets)

  Coordinates = (File, Position)  e.g. (mysql-bin.000003, 73)
  Replica: "start reading HERE"
```

## Why freeze writes

If people keep writing while you dump the database **and** you read `SHOW MASTER STATUS` at a different instant, the dump and the coordinates describe **two different points in time**. So you:

1. Stop writers (`FLUSH TABLES WITH READ LOCK` — blocks InnoDB `COMMIT`)  
2. Read coordinates  
3. Copy data (or you already planned a shutdown snapshot)  
4. Unlock  

**Session 1 must stay open.** Closing that client **releases the lock**.

```
Wrong (race):

  dump data …………… time passes …………… SHOW MASTER STATUS
       ↑                                         ↑
   snapshot at T1                          coords at T2  ← mismatch!

Right (frozen):

  FLUSH TABLES WITH READ LOCK  ── keep Session 1 open ──┐
         │                                              │
         ├─ SHOW MASTER STATUS  (coords)                │
         ├─ take snapshot       (same moment)           │
         └─ UNLOCK / release                            │
```

## Steps

**Session 1** — freeze (keep connected):

```sql
FLUSH TABLES WITH READ LOCK;
```

**Session 2** — bookmark:

```sql
SHOW MASTER STATUS\G
```

```
File: mysql-bin.000003
Position: 73
Binlog_Do_DB: ...
Binlog_Ignore_DB: ...
Executed_Gtid_Set: 3E11FA47-...:1-5
```

Record **File** + **Position** (and GTID set if you use GTIDs). That is where the replica should begin.

```
Two sessions:

  Session 1 (holds lock)          Session 2 (reads bookmark)
  ─────────────────────           ──────────────────────────
  FLUSH … READ LOCK;              
                                  SHOW MASTER STATUS;
  (stay connected!)               copy File + Position
  … snapshot …                    
  UNLOCK TABLES;
```

## Edge cases

| Situation | What to use |
|-----------|-------------|
| Binlog was never enabled | File `''`, Position `4` |
| You’ll **shut down** the source for the snapshot | You can skip the freeze: copy the binlog **index file** with the data. On restart the source starts a **new** binlog; replica starts at the **beginning of that new file**. |

## After you have coords

- **Existing data** → keep the lock, take a snapshot so replica = source, then start replication from these coords.  
- **Brand-new empty pair** → you can release the lock and just point the replica at the source.

```
  Snapshot + coords must tell the SAME story

  Source data @ T  +  binlog (File, Pos) @ T
         │                    │
         └────────┬───────────┘
                  v
            Replica starts clean
```

## Bottom line

Joining a replica = “start at this binlog offset.” Capture that offset while writes are frozen so **snapshot + coordinates tell the same story**.
