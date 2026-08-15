# 1. How to approach System Design?

[Video](https://www.youtube.com/watch?v=1r9bPisYaOQ) · Arpit Bhayani

## Remember this

> Start from the **business need**.  
> Know the core? → **Spiral**. Unsure? → **MVP** (fix what breaks next).  
> Always: **Fence**, **Ask**, **Challenge** (FAC).

## What this is about

**System design** is turning a customer/business problem into a running system (API, app, queue, even hardware). Interviews and real work both fail the same way: jumping to Kafka/Redis before you know the problem. This video is a **method**: pick a growth style, then FAC so you don’t design forever.

## 3 layers (pick one and go deep in an interview)

1. **Big picture** — services and how they talk  
2. **Logic** — algorithms and data  
3. **Hardware** — machines, capacity, backups  

## Two ways to design

| | Spiral | MVP |
|---|--------|-----|
| Start | One strong core you already trust (DB / queue / …) | Tiny Day-0 (1 API + 1 DB) |
| Grow | Add rings around that core | Fix the **next** bottleneck you actually hit |
| When | You’ve seen this problem before | You don’t know the scale path yet |

**Spiral example:** payments DB → payment services → retries/ledger around it.  
**MVP example:** 1 box → add load balancer → add replicas → add queue → split services later.

## Always do FAC

1. **Fence** — what is **out of scope** (don’t design the whole company)  
2. **Ask** — QPS, latency, data size, must-haves vs nice-to-haves  
3. **Challenge** — why this DB? why sync? why this protocol?  

## Interview steps

1. Restate the problem in your words  
2. Fence + ask questions  
3. Draw a simple design, then grow it  
4. Say tradeoffs out loud  

**Don’t:** name-drop Kafka/Redis with no bottleneck.

## Bottom line

Business problem first. Spiral if you know the core; MVP if you don’t. FAC keeps you honest.
