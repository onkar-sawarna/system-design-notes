# 1. How to approach System Design?

[Video](https://www.youtube.com/watch?v=1r9bPisYaOQ) · Arpit Bhayani

## Recall in 10 sec

> **Need → design.** Pick **Spiral** (know the core) or **MVP** (fix what breaks). Always **FCC**: Fence, Clarify, Challenge.

## What it is

System design = turn business/customer needs into something real (app, service, library, hardware).

**3 levels** (interview: pick one, go deep):
1. High-level — boxes & arrows  
2. Logical — algorithms / data  
3. Physical — machines / capacity / backups  

## Two approaches

| | **Spiral** | **Incremental MVP** |
|---|------------|---------------------|
| Start | Trusted **core** (DB/queue/…) | Tiny **Day-0** (1 API + 1 DB) |
| Grow | Rings outward | Fix next bottleneck |
| When | You know the domain | Scale path unclear |
| Vibe | Confident expansion | Startup evolution |

**Spiral example:** payments DB → payment + gateway services → retries  
**MVP example:** 1 box → +LB → +replicas → +queue → split/shard  

Confident core? → Spiral. Unsure? → MVP. Both = divide & conquer.

## Always do FCC

1. **Fence** — infinite features, finite time; set non-goals  
2. **Clarify** — scale, SLA, consistency, must-haves  
3. **Challenge** — why HTTP? why sync? why this DB?  

## Interview cheat sheet

1. Restate business problem  
2. Fence + clarify  
3. Sketch core or Day-0 → evolve with tradeoffs  
4. Challenge 1–2 assumptions out loud  

**Don’t:** Kafka/Redis on day one with no bottleneck story.
