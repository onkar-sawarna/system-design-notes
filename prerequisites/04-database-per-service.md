# 4. Database per Service Pattern

[Video](https://www.youtube.com/watch?v=la2q1vFA5q0) · Arpit Bhayani

## Remember this

> Each service has **its own DB**. Others talk via **API / events**, not tables.  
> Wins: **L-P-S-B-C**. Costs: **T-B-I**.  
> Opposite of shared DB (video 3).

## The story

Think of a food court. The pizza stall owns its oven and toppings; the juice bar owns its fridge. If pizza needs a customer’s name for a receipt, they *ask* the juice bar — they don’t raid the juice fridge for a shared contact list.

That’s database per service: each team keeps its own store (Postgres here, Redis there, S3 for videos) and talks over APIs or events. You get clear ownership and smaller blast radius — chat being down doesn’t take payments with it.

The tradeoff is dinner-party logistics: “pay and ship” is no longer one receipt you stamp once. You need messages, sagas, and more databases to babysit.

## What this is about

**Database per service** means Payment talks only to Payment’s DB; Profile talks only to Profile’s DB. If Payment needs a user’s name, it **calls Profile** (or consumes an event) — it does not `JOIN users`.

That restores ownership after [shared databases](./03-sharing-databases-microservices.md) and lets each domain pick the right store (SQL vs Redis vs S3).

## What it means

No reaching into someone else’s tables. The public contract is HTTP/gRPC/events.

```
  Payment service          Profile service          Chat service
        │                        │                       │
        ▼                        ▼                       ▼
  [Payment Postgres]       [Profile Mongo]         [Chat Redis]
        ▲                        │
        │         HTTP / gRPC    │
        └────────────────────────┘
         "what's this user's name?"
         (never JOIN across DBs)
```

## Why it helps (social network example)

Different jobs need different stores:

| Job | Good fit |
|-----|----------|
| Chat | Fast NoSQL |
| Auth | Normal SQL |
| Profile | Flexible document DB |
| Analytics | Warehouse |
| Videos | File/blob store (S3-like) |

One shared Postgres for all of these is a compromise everywhere.

## Wins — L-P-S-B-C

| | Meaning |
|---|---------|
| **L**oose | Must use APIs → less coupling |
| **P**ick DB | Best tool for each job |
| **S**cale alone | Scale only the busy service |
| **B**last radius | One DB down ≠ whole product down |
| **C**ompliance | GDPR/PCI rules on **one** dataset |

```
  Blast radius:

  Chat DB down  →  chat broken
                    feed / payments / login still up
```

## Costs — T-B-I

1. **T**ransactions across services are hard (no single `COMMIT` for “pay + ship”)  
2. **B**rokers/queues needed to share updates  
3. **I**nfra grows — many DBs to run, backup, monitor  

```
  "Pay and ship" across services:

  Payment ──► [pay DB]     Shipping ──► [ship DB]
       │                        ▲
       └── event / saga ────────┘
       (no single COMMIT across both)
```

## Vs shared DB

| Shared DB | DB per service |
|-----------|----------------|
| Fast to build | True ownership |
| Teams stuck on one schema | Talk via API/events |
| One DB to manage | More DBs + queues |

## Bottom line

Want freedom per domain → **DB per service**.  
Want ship-fast on a small team → shared DB can be fine **for a while**.
