# CHAR vs VARCHAR vs TEXT

[Video](https://www.youtube.com/watch?v=wOAfvwDxsTo) · ~10 min · Arpit Bhayani

## Remember this

> **CHAR(n)** = fixed width (pads with spaces) — usually skip it.  
> **VARCHAR(n)** = variable, max **n** chars — good for short fields + FK/index/DB max length.  
> **TEXT** = “any length” (still has a DB cap, e.g. Postgres ~1GB) — good for long body/bio.  
> Small TEXT can sit **in the row**; long values can go **off-page** (Postgres: **TOAST**). Check your DB docs.

## The story

Imagine packing for a trip with three bag rules.

**CHAR(5)** is a rigid foam case with five slots. You pack “OM” and the airline still charges you for five slots filled with foam (spaces). Annoying, and equality checks get weird because of the padding.

**VARCHAR(50)** is a soft bag with a zipper stop at 50. Name, email, username — you only pay for what you put in, but the bag refuses anything longer than the max.

**TEXT** is a cargo crate for the novel-length bio or blog body. It still has a warehouse limit (your database’s max), but you don’t pretend a bio is “max 255 characters.” Short text often rides with the boarding pass (in the row); a huge blob may get checked to a side belt (off-page storage like Postgres TOAST).

Day to day: skip CHAR, use VARCHAR for short fields with a real max, TEXT for long prose.

## What this is about

When you create a table you must pick a type for strings: name, email, blog body. **CHAR**, **VARCHAR**, and **TEXT** all store characters but differ in **max length**, **padding**, **indexing/FK rules**, and whether huge values live **on the main row** or on a **side page**. Myths (“TEXT is always slow / always off-row”) are often wrong on modern Postgres/MySQL.

## The three types

Picture three drawers for text:

```
CHAR(5)     | o | m |   |   |   |   ← always 5 slots; short values get space-padded
VARCHAR(5)  | o | m |               ← only what you typed (up to max 5)
TEXT        | …as long as you need… | ← huge body; DB still has a hard cap
```

| Type | Behavior | Typical use |
|------|----------|-------------|
| **CHAR(n)** | Always width **n**; short values get **space-padded** | Rarely useful today (old fixed-width codes) |
| **VARCHAR(n)** | Stores only what you give; errors if > n | name, email, username |
| **TEXT** | Very long strings (limit is DB-specific) | bio, blog body, description |

Limits are in **characters**, not bytes (Unicode can be multi-byte). Exact max `n` depends on the engine — read the docs.

## Why CHAR is usually a bad pick

- No real **speed** win in modern MySQL/Postgres  
- No **storage** win — `"om"` in `CHAR(5)` still occupies 5 characters of space  
- Padding with spaces causes weird equality / trim bugs  

```
CHAR(5) storing "om":

  | o | m |   |   |   |   ← three trailing spaces you didn't ask for
```

→ Prefer **VARCHAR** over **CHAR** almost always.

## Common myths (busted)

1. **“TEXT is always stored separately”** — false. Short TEXT can be **inline** with the row.  
2. **“VARCHAR is always inline”** — false. Very long VARCHAR can be moved to **another page** + pointer (so main rows stay short).  

Extra page reads = slightly slower **when you always fetch the big field**. That’s the tradeoff for packing more rows per page on normal queries.

```
Myth:  TEXT always off-row     Reality: short TEXT can live in the row
Myth:  VARCHAR always in-row   Reality: huge VARCHAR can go off-page too
```

## What is TOAST? (Postgres)

**TOAST** = **The Oversized-Attribute Storage Technique**.

How Postgres handles **fat column values** so the main row stays short:

1. Value too big for comfort on the main page  
2. May **compress** it  
3. And/or move it to a **separate TOAST table**  
4. Main row keeps only a **small pointer**

```
Main table page (keep rows short):

  +------+--------+------------------+
  | id   | name   | bio              |
  | 42   | Ada    | [pointer →]      |
  +------+--------+--------|---------+
                           |
                           v
              TOAST side table (the huge text…)
              +---------------------------+
              | "Once upon a time…"       |
              +---------------------------+
```

| | |
|---|---|
| Why | Shorter main rows → more rows per page → better normal queries |
| Cost | Reading that big field may need **extra disk pages** |

**Remember:** TOAST = “too big for the main row → store aside, leave a pointer.”  
MySQL has a similar off-page idea; **TOAST** is the Postgres name. Tunables decide *when* inline vs off-page.

## VARCHAR vs TEXT — when to pick

**Use VARCHAR when:**
- You need a **foreign key** on that column (TEXT often can’t be an FK)  
- You want fast **exact match / index** lookups (`email = …`)  
- You want a **max length** enforced in the DB (e.g. bio ≤ 120)

**Use TEXT when:**
- Content is large and flexible (blog, description)  
- You don’t need FK on that column  

```
  email / username / title  →  VARCHAR(n)
  blog body / long bio      →  TEXT
```

Habit: short strings → VARCHAR; big blobs of words → TEXT.

## Performance note

In current MySQL/Postgres there is **no big speed difference** between CHAR / VARCHAR / TEXT for typical sizes. CHAR wastes space on padding. Length checks on VARCHAR/TEXT cost almost nothing.

## Bottom line

Skip CHAR.  
Short indexed / FK / capped fields → **VARCHAR**.  
Long free-form content → **TEXT**.  
Confirm storage/TOAST rules in **your** database docs.
