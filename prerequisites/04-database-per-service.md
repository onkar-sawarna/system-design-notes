# 4. Database per Service Pattern

[Video](https://www.youtube.com/watch?v=la2q1vFA5q0) · Arpit Bhayani

## Remember this

> Each service has **its own DB**. Others talk via **API / events**, not tables.  
> Wins: **L-P-S-B-C**. Costs: **T-B-I**.  
> Opposite of shared DB (video 3).

## What this is about

**Database per service** means Payment talks only to Payment’s DB; Profile talks only to Profile’s DB. If Payment needs a user’s name, it **calls Profile** (or consumes an event) — it does not `JOIN users`. That restores ownership after [shared databases](./03-sharing-databases-microservices.md) and lets each domain pick the right store (SQL vs Redis vs S3).

## What it means

No reaching into someone else’s tables. The public contract is HTTP/gRPC/events.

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

## Costs — T-B-I

1. **T**ransactions across services are hard (no single `COMMIT` for “pay + ship”)  
2. **B**rokers/queues needed to share updates  
3. **I**nfra grows — many DBs to run, backup, monitor  

## Vs shared DB

| Shared DB | DB per service |
|-----------|----------------|
| Fast to build | True ownership |
| Teams stuck on one schema | Talk via API/events |
| One DB to manage | More DBs + queues |

## Bottom line

Want freedom per domain → **DB per service**.  
Want ship-fast on a small team → shared DB can be fine **for a while**.
