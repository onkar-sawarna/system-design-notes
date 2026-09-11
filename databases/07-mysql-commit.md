# START TRANSACTION, COMMIT, ROLLBACK (MySQL 8)

[Docs](https://dev.mysql.com/doc/refman/8.0/en/commit.html) · MySQL

## Remember this

> **Autocommit is on** — each statement is its own tiny txn.  
> Wrap multi-step work: `START TRANSACTION` … `COMMIT` (or `ROLLBACK`).  
> Stick to **one transactional engine** (InnoDB). Mixed InnoDB + MyISAM → `ROLLBACK` can’t undo everything.

## The story

Imagine transferring ₹500 from your wallet to a friend’s. Step 1: take ₹500 out. Step 2: put ₹500 in. If the power dies after step 1, money vanished into the void — unless both steps were one sealed deal.

MySQL’s default **autocommit** is like stamping each sticky note “done” the moment you write it. Fine for “rename this user.” Terrible for money moves.

So you say **START TRANSACTION** (open the sealed envelope), debit A, credit B, then **COMMIT** (glue it shut forever) or **ROLLBACK** (tear up the whole envelope). Stick to one engine that supports this (**InnoDB**). Mix in an old non-transactional table and rollback is like erasing half the receipt — the other half already stuck.

## What this is about

A **transaction** is a group of SQL statements that should all succeed or all fail (the “A” in ACID — atomicity). MySQL’s default is **autocommit**: every single statement is committed as soon as it succeeds. That is fine for `UPDATE users SET name=… WHERE id=1`. It is **not** fine for “debit account A and credit account B” — you need both to land together.

This page is the official control surface: `START TRANSACTION` / `BEGIN`, `COMMIT`, `ROLLBACK`, and `SET autocommit`.

```
Autocommit ON (default):

  UPDATE A …;   →  committed immediately
  UPDATE B …;   →  committed immediately
  (if B fails, A already stuck — bad for money moves)

Explicit transaction:

  START TRANSACTION
       │
       ├─ debit A
       ├─ credit B
       │
       ├─ both OK?  → COMMIT   (make permanent)
       └─ anything fails? → ROLLBACK  (undo all)
```

## Defaults

Success of a lone statement = committed. You **cannot** `ROLLBACK` it later. If that one statement errors, MySQL rolls **that statement** back.

## Explicit control

```sql
START TRANSACTION;   -- or BEGIN [WORK]
-- several statements that must succeed together
COMMIT;              -- make permanent
-- or ROLLBACK;      -- undo all of them
```

`START TRANSACTION` turns autocommit off until commit/rollback, then restores the previous mode.  
`SET autocommit=0` keeps it off for the **whole session** until you commit (and you must remember to commit).

```
Session modes:

  autocommit=1  →  each statement is its own mini-txn
  START TRANSACTION → pause autocommit until COMMIT / ROLLBACK
  autocommit=0  →  off for the whole session (don't forget to COMMIT)
```

## START TRANSACTION modifiers

| Clause | Effect |
|--------|--------|
| `WITH CONSISTENT SNAPSHOT` | InnoDB consistent read — only useful at **REPEATABLE READ**; ignored at other isolation levels |
| `READ ONLY` | No writes; InnoDB can skip some locking/optimizations for readers |
| `READ WRITE` | Default; allows writes |

## COMMIT / ROLLBACK extras

- `AND CHAIN` — end this txn, immediately start another with the **same** isolation + access mode  
- `AND RELEASE` — end txn and **disconnect** the client  
- `WORK` is optional noise (`COMMIT WORK` ≡ `COMMIT`)

## Gotchas that matter in production

1. **Mixed engines break atomicity.** InnoDB + MyISAM in one txn: non-transactional changes **stick** even on `ROLLBACK`. Use InnoDB.  
2. **Starting a txn commits any pending one** — and releases `LOCK TABLES`.  
3. **Binlog** is written as one chunk on `COMMIT`. Rolled-back txns are usually **not** logged (except when nontransactional tables were touched).  
4. Inside stored procedures use `START TRANSACTION` — the parser treats `BEGIN` as a **block**, not a txn.  
5. JDBC / ORMs often have their own `begin()` / `commit()` — use those instead of raw SQL when the driver owns the connection.

```
Mixed engines trap:

  InnoDB change  ──┐
  MyISAM change  ──┼── ROLLBACK
                   │
                   ├─ InnoDB: undone ✓
                   └─ MyISAM: still there ✗   ← atomicity broken
```

## Bottom line

Autocommit = every statement is a txn. Multi-step work needs an explicit txn so **all changes land or none do**.
