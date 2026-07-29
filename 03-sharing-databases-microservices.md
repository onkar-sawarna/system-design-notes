# 3. Sharing Databases in Microservices

[Video](https://www.youtube.com/watch?v=tV11trlimLk) · Arpit Bhayani

## Recall in 10 sec

> Shared DB = **skip the API**, talk to the DB directly. Fast & simple, but you pay with **tight coupling**. Remember **4Cs**: internals leak, logic Copied, Corruption risk, Contention/abuse. OK when lean/stable; mitigate with ACL + read replicas.

## What it is

Service B needs Service A’s data → instead of calling A’s API, B **reads/writes A’s database**.

Example: Analytics writes `total_views` straight into Blogs DB.

## Why people do it (pros)

- Simplest integration — no middleman  
- No extra network hop → lower latency  
- Faster shipping, less cross-team coordination  
- Simpler ops (no connection pools / retries between services)

## 4 challenges — remember **I-L-C-A**

| | Problem | Why it hurts |
|---|---------|--------------|
| **I**nternals leak | Other teams learn schema, soft-delete, normalization | Schema change needs everyone’s OK → **no autonomy** |
| **L**ogic duplicated | Same join/business query copied in 3 services | One schema tweak → redeploy all |
| **C**orruption risk | Any writer can delete/corrupt shared data | Need DB ACLs (table/column permissions) |
| **A**buse / contention | One heavy query starves everyone | No easy rate-limit at DB; blast radius is shared |

Breaks the two microservice ideals: **loose coupling** + **high cohesion**.

## When it’s actually fine

1. **Small / lean team** — speed > purity; business may not survive over-engineering  
2. **Stable schema** — you know it won’t churn for years  
3. **Reads off a replica** — critical writes stay on primary; analytics hits replica (seconds of lag OK)

## Rule of thumb

Not black/white. Use when strengths beat costs for *your* stage. Default long-term: prefer API ownership — but shared DB is a valid pragmatic shortcut.
