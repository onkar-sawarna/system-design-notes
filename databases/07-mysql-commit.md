# START TRANSACTION, COMMIT, ROLLBACK (MySQL 8)

[Docs](https://dev.mysql.com/doc/refman/8.0/en/commit.html) · MySQL

## Remember this

> **Autocommit is on** — each statement is its own tiny txn.  
> Wrap multi-step work: `START TRANSACTION` … `COMMIT` (or `ROLLBACK`).  
> Stick to **one transactional engine** (InnoDB). Mixed InnoDB + MyISAM → `ROLLBACK` can’t undo everything.

## What this is about

A **transaction** is a group of SQL statements that should all succeed or all fail (the “A” in ACID — atomicity). MySQL’s default is **autocommit**: every single statement is committed as soon as it succeeds. That is fine for `UPDATE users SET name=… WHERE id=1`. It is **not** fine for “debit account A and credit account B” — you need both to land together.

This page is the official control surface: `START TRANSACTION` / `BEGIN`, `COMMIT`, `ROLLBACK`, and `SET autocommit`.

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

## Bottom line

Autocommit = every statement is a txn. Multi-step work needs an explicit txn so **all changes land or none do**.
