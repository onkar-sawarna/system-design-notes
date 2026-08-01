# 3. Sharing Databases in Microservices

[Video](https://www.youtube.com/watch?v=tV11trlimLk) · Arpit Bhayani

## Remember this

> Shared DB = Service B talks to Service A’s database **directly** (no API).  
> Fast and simple. Cost = **tight coupling**.  
> 4 pains: **I-L-C-A** (Internals, Logic copy, Corruption, Abuse).

## What it means

Analytics needs blog data → it writes into the **Blogs DB** itself, instead of calling the Blogs API.

## Why people like it

- Easy to wire up  
- No middle service  
- Faster (one less network hop)  
- Teams ship quicker  

## 4 problems — I-L-C-A

| | Problem | In plain words |
|---|---------|----------------|
| **I** | Internals leak | Other team learns your tables/schema → you can’t change freely |
| **L** | Logic copied | Same query lives in 3 services → one change, three deploys |
| **C** | Corruption | Any service can wipe/break shared data |
| **A** | Abuse | One heavy query slows everyone |

This hurts the two microservice goals: **loose coupling** and **clear ownership**.

## When it’s OK

1. Small team — speed matters more than perfect design  
2. Schema won’t change much  
3. Put heavy reads on a **read replica**  

## Bottom line

Not always wrong. Use it when speed wins. Long term, prefer each service owns its data behind an API.
