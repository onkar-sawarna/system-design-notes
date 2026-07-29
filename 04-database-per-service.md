# 4. Database per Service Pattern

[Video](https://www.youtube.com/watch?v=la2q1vFA5q0) · Arpit Bhayani

## Recall in 10 sec

> Each service **owns its DB** → autonomy + right DB for the job. Wins: **loose coupling, pick DB, scale alone, small blast radius, compliance**. Costs: **distributed txns, brokers, more infra**. Opposite of shared-DB (video 3).

## What it is

Every microservice has **its own database**. Other services talk via **API / events** — never by poking its tables.

## Why it matters (social network example)

One shared SQL DB can’t fit every workload well:

| Service | Fit |
|---------|-----|
| Chat | Partitioned NoSQL (Cassandra-like) |
| Auth | Relational + replicas (MySQL-like) |
| Profile | Schemaless doc DB (Mongo-like) |
| Analytics | Columnar warehouse (Redshift-like) |
| Videos | Blob store (S3-like) |

→ polyglot persistence becomes natural.

## Advantages — remember **L-P-S-B-C**

| | Win |
|---|-----|
| **L**oose coupling | Can’t touch others’ DBs → must use APIs |
| **P**ick the right DB | Graph for relations, SQL for auth, etc. |
| **S**cale independently | Vertical / horizontal / replicas / shards per service |
| **B**last radius small | Profile DB down ≠ payments stuck |
| **C**ompliance scoped | Change rules on a slice of data, not everything |

## Downsides — remember **T-B-I**

1. **T**ransactions across services → distributed / expensive / complex  
2. **B**rokers needed to push updates (events/queues) → more moving parts  
3. **I**nfra bloat → many DBs to run, tune, and staff expertise for  

## Vs shared DB (video 3)

| Shared DB | DB per service |
|-----------|----------------|
| Fast to ship | True autonomy |
| Tight coupling | API/event coupling |
| One DB to run | Many DBs + brokers |
| Easy cross-service joins | No cheap joins — compose via APIs/events |

## Rule of thumb

Want autonomy + performance per domain → **DB per service**.  
Want speed on a lean team / stable schema → shared DB can still win short-term.
