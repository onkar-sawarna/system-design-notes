# Obtaining MySQL source binlog coordinates

[Docs](https://dev.mysql.com/doc/refman/8.0/en/replication-howto-masterstatus.html) · MySQL 8.0

## Remember this

> Replica must start at a **point in the source binlog**: `(File, Position)`.  
> Freeze writes → `SHOW MASTER STATUS` → copy those coords (and usually a snapshot).  
> Don’t close the session that holds `FLUSH TABLES WITH READ LOCK` or the lock drops.

## What this is about

MySQL **replication** means a **replica** (read copy) replays the **source**’s **binary log** — an ordered stream of committed changes. To attach a new replica you must tell it: “start reading at **this file**, **this byte offset**.” Those two numbers are the **binlog coordinates**. If they don’t match the data you copied onto the replica, you skip events or apply them twice.

This doc is the official “how to read that bookmark safely” while you also snapshot the data.

## Why freeze writes

If people keep writing while you dump the database **and** you read `SHOW MASTER STATUS` at a different instant, the dump and the coordinates describe **two different points in time**. So you:

1. Stop writers (`FLUSH TABLES WITH READ LOCK` — blocks InnoDB `COMMIT`)  
2. Read coordinates  
3. Copy data (or you already planned a shutdown snapshot)  
4. Unlock  

**Session 1 must stay open.** Closing that client **releases the lock**.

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

## Edge cases

| Situation | What to use |
|-----------|-------------|
| Binlog was never enabled | File `''`, Position `4` |
| You’ll **shut down** the source for the snapshot | You can skip the freeze: copy the binlog **index file** with the data. On restart the source starts a **new** binlog; replica starts at the **beginning of that new file**. |

## After you have coords

- **Existing data** → keep the lock, take a snapshot so replica = source, then start replication from these coords.  
- **Brand-new empty pair** → you can release the lock and just point the replica at the source.

## Bottom line

Joining a replica = “start at this binlog offset.” Capture that offset while writes are frozen so **snapshot + coordinates tell the same story**.
