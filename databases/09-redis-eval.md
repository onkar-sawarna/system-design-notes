# Redis EVAL (Lua scripts)

[Docs](https://redis.io/docs/latest/commands/eval/) · Redis

## Remember this

> `EVAL` runs Lua **inside Redis**, as **one atomic unit**.  
> No other client interleaves mid-script → check-then-set, locks, rate limits without races.  
> Declare **every key** up front. Pass values in **`ARGV`**, don’t bake them into the script string.

## What this is about

Redis commands are already atomic one-by-one, but **two** commands from your app are not: another client can sneak in between `GET` and `SET`. **EVAL** sends a small **Lua** program to Redis so “read this, maybe write that” runs as **one** step. That is how people implement compare-and-delete locks, sliding-window rate limits, and other check-then-act logic without a race.

Lua here is Redis’s embedded 5.1 interpreter — not a general app server. Keep scripts tiny.

## Syntax

```
EVAL script numkeys [key ...] [arg ...]
```

| Arg | Meaning |
|-----|---------|
| `script` | Lua source code |
| `numkeys` | How many of the next args are **keys** |
| `key…` | Keys the script may touch → Lua global `KEYS` |
| `arg…` | Extra values → Lua global `ARGV` |

```
> EVAL "return ARGV[1]" 0 hello
"hello"
```

(`0` = no keys; `hello` is `ARGV[1]`.)

## Rules that matter

1. **List every key** in the key arguments. Do **not** invent key names inside the script from string concatenation. Redis Cluster routes by key slot; undeclared keys can hit the wrong node or break the script.  
2. **Pass values via `ARGV`.** If you paste the user id into the Lua source, every call is a **new** script → Redis caches it → memory bloat. Redis 7.4+ LRU-evicts EVAL scripts when the cache is full.  
3. Time complexity = whatever the script does. A long loop blocks **all** other Redis commands (single-threaded). Keep scripts short.

## Production habit

`SCRIPT LOAD` once, then `EVALSHA <hash> …` so you don’t ship the full source on every call.

## Bottom line

`EVAL` = a tiny transactional program **on** Redis. Keys explicit, args in `ARGV`, scripts short.
