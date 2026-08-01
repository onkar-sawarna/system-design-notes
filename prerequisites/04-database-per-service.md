# 4. Database per Service Pattern

[Video](https://www.youtube.com/watch?v=la2q1vFA5q0) · Arpit Bhayani

## Remember this

> Each service has **its own DB**. Others talk via **API / events**, not tables.  
> Wins: **L-P-S-B-C**. Costs: **T-B-I**.  
> Opposite of shared DB (video 3).

## What it means

Payment service → Payment DB.  
Profile service → Profile DB.  
No reaching into someone else’s tables.

## Why it helps (social network)

Different jobs need different stores:

| Job | Good fit |
|-----|----------|
| Chat | Fast NoSQL |
| Auth | Normal SQL |
| Profile | Flexible document DB |
| Analytics | Warehouse |
| Videos | File/blob store (S3-like) |

## Wins — L-P-S-B-C

| | Meaning |
|---|---------|
| **L**oose | Must use APIs → less coupling |
| **P**ick DB | Best tool for each job |
| **S**cale alone | Scale only the busy service |
| **B**last radius | One DB down ≠ whole product down |
| **C**ompliance | Change rules on one data set |

## Costs — T-B-I

1. **T**ransactions across services are hard  
2. **B**rokers/queues needed to share updates  
3. **I**nfra grows — many DBs to run  

## Vs shared DB

| Shared DB | DB per service |
|-----------|----------------|
| Fast to build | True ownership |
| Teams get stuck together | Talk via API/events |
| One DB to manage | More DBs + queues |

## Bottom line

Want freedom and speed per domain → **DB per service**.  
Want ship-fast on a small team → shared DB can be fine for a while.
