# 1. How to approach System Design?

[Video](https://www.youtube.com/watch?v=1r9bPisYaOQ) · Arpit Bhayani

## Remember this

> Start from the **business need** (who hurts, what breaks).  
> Know the core? → **Spiral**. Unsure? → **MVP** (fix what breaks next).  
> Always: **Fence**, **Ask**, **Challenge** (FAC).

## The story

Imagine a friend asks you to “design a kitchen for a restaurant.” You don’t start by naming ovens and fridges. You ask: how many covers a night? takeout or dine-in? what breaks if the grill dies?

That’s system design. If you’ve built kitchens like this before, you start from a trusted core (the grill line) and spiral outward — prep, plating, delivery. If you’ve never done it, you open with a tiny Day-0 setup (one stove, one fridge) and only add a second oven when the first one is actually the bottleneck.

FAC is your guardrail: fence what’s *not* your problem, ask the numbers, challenge every fancy tool someone wants to name-drop.

## What this is about

**System design** is turning a customer or business problem into something that runs — an API, an app, a queue, sometimes even hardware. Interviews and real work fail the same way: jumping to Kafka or Redis before you know the problem.

This video is a **method**: pick how you’ll grow the design, then use FAC so you don’t design forever.

## 3 layers (pick one and go deep in an interview)

```
┌─────────────────────────────────────┐
│  1. Big picture                     │  ← services & how they talk
│     ┌───────────────────────────┐   │
│     │  2. Logic                 │   │  ← algorithms & data shapes
│     │     ┌─────────────────┐   │   │
│     │     │  3. Hardware    │   │   │  ← machines, capacity, backups
│     │     └─────────────────┘   │   │
│     └───────────────────────────┘   │
└─────────────────────────────────────┘
```

In an interview you usually stay at layer 1–2 unless they ask for capacity.

## Two ways to design

| | Spiral | MVP |
|---|--------|-----|
| Start | One strong core you already trust (DB / queue / …) | Tiny Day-0 (1 API + 1 DB) |
| Grow | Add rings around that core | Fix the **next** bottleneck you actually hit |
| When | You’ve seen this problem before | You don’t know the scale path yet |

```
SPIRAL                              MVP
                                    Day 0:  [API] → [DB]
   ┌── retries / ledger ──┐              │
   │  ┌─ payment svc ─┐   │              ▼ traffic grows
   │  │  [payments DB] │   │         [LB] → [API] → [DB]
   │  └────────────────┘   │              │
   └───────────────────────┘              ▼ writes heavy
                                   [LB] → [API] → [queue] → [workers]
```

**Spiral example:** payments DB → payment services → retries/ledger around it.  
**MVP example:** 1 box → add load balancer → add replicas → add queue → split services later.

## Always do FAC

```
  Fence          Ask              Challenge
  ─────          ───              ─────────
  What's OUT     QPS? latency?    Why this DB?
  of scope?      data size?       Why sync?
  Don't design   must-have vs     Why this
  the company.   nice-to-have?    protocol?
```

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
