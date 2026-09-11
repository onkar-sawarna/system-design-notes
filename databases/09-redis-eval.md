# Redis EVAL & EVAL_RO (Lua scripts)

[EVAL](https://redis.io/docs/latest/commands/eval/) · [EVAL_RO](https://redis.io/docs/latest/commands/eval_ro/) · Redis

## Remember this

> **EVAL** = run a small Lua program **inside Redis** as **one atomic step**.  
> No other client sneaks in mid-script → safe check-then-set, locks, rate limits.  
> List **every key** up front; put values in **`ARGV`** (don’t paste them into the script text).  
> **EVAL_RO** = same idea, but **read-only** — any write command fails (since Redis 7.0).

## The story

Imagine two roommates sharing one bathroom lock. You check the door: empty. Before you lock it, your roommate checks, also sees empty, and both of you claim it. Chaos.

In Redis, `GET` then `SET` from your app is the same race: another client can sneak between the two commands.

**EVAL** is you handing Redis a tiny recipe in **Lua** (a small scripting language) and saying: “do this whole check-then-lock as **one** job — nobody else runs until you finish.” Safe for locks, rate limits, “delete only if I still own it.”

List every key you’ll touch up front; put values in `ARGV` (arguments), don’t paste secrets into the script text. **EVAL_RO** is the same kitchen pass but “look only — if the recipe tries to write, fail.”

## What this is about (plain English)

One Redis command is already atomic. But two commands from your app are **not**:

```
Without a script (race):

  You:    GET lock  →  empty
  Other:  SET lock "theirs"     ← sneaks in
  You:    SET lock "mine"       ← you overwrite them by accident
```

**EVAL** sends a tiny Lua script so Redis does “read, then maybe write” as **one** job. Nobody else runs between those steps.

```
With EVAL:

  You:  EVAL { if lock==mine then DEL }   ← whole thing is one unit
        (other clients wait until the script finishes)
```

Think of it as a mini stored procedure living **on** Redis — not a general app server. Keep scripts short.

## EVAL vs EVAL_RO

| | **EVAL** | **EVAL_RO** |
|--|----------|-------------|
| Since | 2.6 | 7.0 |
| Can modify data? | Yes (`SET`, `DEL`, …) | **No** — write commands error |
| Use when | Locks, counters, rate limits that change keys | Safe reads / replicas / “I only want to look” |

```
EVAL     →  script may read AND write
EVAL_RO  →  script may only read

  SET mykey "Hello"
  EVAL_RO "return redis.call('GET', KEYS[1])" 1 mykey
  → "Hello"

  EVAL_RO "return redis.call('DEL', KEYS[1])" 1 mykey
  → ERROR: Write commands are not allowed from read-only scripts
```

Use **EVAL_RO** when you want the server (and operators) to **guarantee** the script won’t change data — e.g. against replicas or in strict read paths.

## Syntax (same shape for both)

```
EVAL    script numkeys [key ...] [arg ...]
EVAL_RO script numkeys [key ...] [arg ...]
```

| Piece | Meaning |
|-------|---------|
| `script` | Lua source code |
| `numkeys` | How many of the next args are **keys** |
| `key…` | Keys the script may touch → Lua `KEYS` |
| `arg…` | Extra values → Lua `ARGV` |

```
  EVAL "return ARGV[1]"  0  hello
                         │    └── ARGV[1] = "hello"
                      numkeys = 0 (no keys)

  EVAL "…"  2  user:1  cart:1  42  "ok"
            │   └───┬───┘       └───┬──┘
            │    KEYS[1], KEYS[2]  ARGV[1], ARGV[2]
         numkeys = 2
```

## Rules that matter

```
  ✓ Pass every key in the key list     ✗ Build key names inside Lua with concat
  ✓ Put user ids / values in ARGV      ✗ Paste "user:42" into the script string
  ✓ Keep scripts tiny                  ✗ Long loops (block the whole Redis process)
```

1. **Declare every key** — Redis Cluster routes by key slot; inventing keys inside the script can hit the wrong node.  
2. **Values via `ARGV`** — embedding values creates a **new** script every call → cache bloat. Redis 7.4+ eventually evicts old EVAL scripts (LRU).  
3. **Complexity = script cost** — Redis is single-threaded for commands; a slow script stalls everyone.

## Production habit

```
  SCRIPT LOAD "…"   →  get sha1 hash once
  EVALSHA <sha> …   →  run by hash (less network traffic)
```

Same pattern exists for read-only: prefer loaded scripts + `EVALSHA` / read-only variants where your client supports them.

## When to reach for which

| Need | Use |
|------|-----|
| Atomic “if still mine, delete lock” | **EVAL** |
| Sliding-window rate limit that INCR/EXPIRE | **EVAL** |
| Multi-key read logic with no writes | **EVAL_RO** |
| Running on a replica / read-only path | **EVAL_RO** |

## Bottom line

**EVAL** = tiny atomic Lua **on** Redis (can write).  
**EVAL_RO** = same, but **read-only** — writes are rejected.  
Keys in `KEYS`, values in `ARGV`, scripts short.
