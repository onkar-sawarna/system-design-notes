# 3. Sharing Databases in Microservices

[Video](https://www.youtube.com/watch?v=tV11trlimLk) · Arpit Bhayani

## Remember this

> Shared DB = Service B talks to Service A’s database **directly** (no API).  
> Fast and simple. Cost = **tight coupling**.  
> 4 pains: **I-L-C-A** (Internals, Logic copy, Corruption, Abuse).

## The story

Picture two roommates. One keeps a personal notebook of recipes. The other starts flipping through it whenever they cook — no asking, just grab the book. Shipping dinner is fast. Then the first roommate renames a section, and the second’s notes all break. Worse: someone scribbles “delete this page” and ruins the only copy.

That’s a shared database: Service B reaches into Service A’s tables instead of knocking on the API door. You skip a hop and feel clever — until schema ownership dissolves and one heavy report query starves everyone else.

Fine for a tiny flat-share. As the household grows, you want each person to own their notebook and answer requests politely.

## What this is about

In a **monolith**, one app owns one database. After you split into **microservices**, the temptation is: Analytics still needs blog posts, so it **SELECTs from the Blogs table** instead of calling the Blogs API.

That is a **shared database**. It ships features fast and then makes schema changes and ownership a nightmare. Opposite pattern: [database per service](./04-database-per-service.md).

## What it means

Service B opens a connection to Service A’s DB and reads/writes **tables**, not HTTP/gRPC.

```
  GOOD (via API)                    BAD (shared DB)

  Analytics ──HTTP──► Blogs         Analytics ──────┐
                         │                          │
                         ▼                          ▼
                      [Blogs DB]              [Blogs DB] ◄── Blogs service
                                              (two owners of one table)
```

## Why people like it

- Easy to wire up  
- No extra hop through a service  
- Faster (skip a network call)  
- Small teams ship quicker  

## 4 problems — I-L-C-A

| | Problem | In plain words |
|---|---------|----------------|
| **I** | Internals leak | Other team learns your tables → you can’t rename columns freely |
| **L** | Logic copied | Same query lives in 3 services → one product change, three deploys |
| **C** | Corruption | Any service can `DELETE` or break invariants you thought you owned |
| **A** | Abuse | One heavy report query saturates the DB for everyone |

```
  I  schema change  →  other team's queries break
  L  "how we filter posts" copied in 3 places
  C  Analytics runs DELETE FROM posts  (oops)
  A  giant report query  →  blogs site times out
```

This fights the two microservice goals: **loose coupling** and **clear ownership**.

## When it’s OK

1. Tiny team — speed > perfect boundaries  
2. Schema is basically frozen  
3. Heavy reads go to a **read replica**, not the writer  

## Bottom line

Not always wrong. Use it when ship-fast wins. Long term, each service should own its data behind an API.
