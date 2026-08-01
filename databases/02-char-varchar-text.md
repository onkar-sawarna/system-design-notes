# CHAR vs VARCHAR vs TEXT

[Video](https://www.youtube.com/watch?v=wOAfvwDxsTo) · ~10 min · Arpit Bhayani

## Remember this

> **CHAR(n)** = fixed width (pads with spaces) — usually skip it.  
> **VARCHAR(n)** = variable, max **n** chars — good for short fields + FK/index/DB max length.  
> **TEXT** = “any length” (still has a DB cap, e.g. Postgres ~1GB) — good for long body/bio.  
> Small TEXT can sit **in the row**; long values can go **off-page** (Postgres: **TOAST**). Check your DB docs.

## The three types

| Type | Behavior | Typical use |
|------|----------|-------------|
| **CHAR(n)** | Always width **n**; short values get **space-padded** | Rarely useful today |
| **VARCHAR(n)** | Stores only what you give; errors if > n | name, email, username |
| **TEXT** | Very long strings (limit is DB-specific) | bio, blog body, description |

Limits are in **characters**, not bytes (Unicode can be multi-byte). Exact max **n** depends on DB (e.g. Postgres vs MySQL) — read the docs.

## Why CHAR is usually a bad pick

- No real **speed** win in modern MySQL/Postgres  
- No **storage** win — `"om"` in `CHAR(5)` still takes space like 5 chars  
- Padding with spaces causes weird bugs  

→ Prefer **VARCHAR** over **CHAR** almost always.

## Common myths (busted)

1. **“TEXT is always stored separately”** — false. Short TEXT can be **inline** with the row.  
2. **“VARCHAR is always inline”** — false. Very long VARCHAR can be moved to **another page** + pointer (keep rows short).  

Extra page reads = slightly slower when you always fetch the big field. That’s the tradeoff for short rows.

## What is TOAST? (Postgres)

**TOAST** = **The Oversized-Attribute Storage Technique**.

How Postgres handles **fat column values** so the main row stays short:

1. Value too big for comfort on the main page  
2. May **compress** it  
3. And/or move it to a **separate TOAST table**  
4. Main row keeps only a **small pointer**

```
main row:  id | name | [pointer]
                         ↓
              toast side table:  huge text…
```

| | |
|---|---|
| Why | Shorter main rows → more rows per page → better normal queries |
| Cost | Reading that big field may need **extra disk pages** |

**Remember:** TOAST = “too big for the main row → store aside, leave a pointer.”  
MySQL has a similar off-page idea; **TOAST** is the Postgres name. Tunables decide *when* inline vs off-page — check docs.

## VARCHAR vs TEXT — when to pick

**Use VARCHAR when:**
- You need a **foreign key** on that column (TEXT often can’t)  
- You want fast **exact match / index** lookups (email = …)  
- You want a **max length** enforced in the DB (e.g. bio ≤ 120)

**Use TEXT when:**
- Content is large and flexible (blog, description)  
- You don’t need FK on that column  

**Oversimple habit:** short strings → VARCHAR; big blobs of words → TEXT.

## Performance note

In current MySQL/Postgres: **no big speed difference** between CHAR / VARCHAR / TEXT.  
CHAR wastes space on padding. Length checks on VARCHAR/TEXT cost almost nothing.

## Bottom line

Skip CHAR.  
Short indexed / FK / capped fields → **VARCHAR**.  
Long free-form content → **TEXT**.  
Always confirm storage/TOAST rules in **your** database docs.
