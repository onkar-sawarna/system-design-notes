# How Giphy uses CDN to serve 10B GIFs/day

[Video](https://www.youtube.com/watch?v=-bo7oVejgRM) · ~16 min · Arpit Bhayani

## Remember this

> CDN = **geo-distributed cache** between user and origin.  
> Giphy caches **media + some APIs** (search/trending), not auth.  
> Smart bits: **route TTL**, **response TTL (max-age)**, **origin shield**, **surrogate keys** (tag → purge groups).

## The story

Giphy ships GIFs at mind-bending scale — think billions a day.
If every phone in India and Brazil fetched the same file from one warehouse in Virginia,
you’d pay latency and origin cost for every hop.

So they put mini warehouses (CDN edges) near people.
Most requests never travel to the main warehouse; they grab a local copy.
The hard part isn’t “cache the file” — it’s knowing when that copy is stale,
how long each route may keep it, and how to yank a whole *group* of GIFs
when something changes (surrogate keys), without waking the entire planet.
An origin shield is the VIP receiving desk: edges talk to one shield first,
so the main warehouse isn’t hammered by every region at once.

## What this is about

Giphy serves on the order of **10 billion GIFs a day**. Those files are large; if every phone fetched them from **one** origin (S3/API in one region), latency and origin cost would explode.

They put a **CDN** (Fastly) in front: copies of GIFs (and some JSON APIs) live on **edge** servers near users.

This is the applied version of [what a CDN is](../networking/02-what-is-a-cdn.md). The interesting bits are **how they expire and purge** at this scale.

## What a CDN is (quick)

Think of a **network of mini warehouses** near users. The main warehouse is the **origin**. Edges hold copies so most people don’t travel to the main warehouse.

```
  User (India)          User (US)            User (EU)
       │                    │                    │
       ▼                    ▼                    ▼
  [Edge Mumbai]        [Edge Virginia]      [Edge Frankfurt]
       │                    │                    │
       │         cache HIT? │                    │
       │    yes → return    │                    │
       │    no  ↓           │                    │
       └────────────────────┼────────────────────┘
                            ▼
                     ┌────────────┐
                     │   Origin   │  S3 / API (source of truth)
                     └────────────┘
                            │
                     fill edge cache → respond
```

- Edges worldwide → low latency for fat media  
- Origin = S3 / API = source of truth  

## What they cache

| Cache | Why |
|-------|-----|
| GIFs / images / video | Heavy files; obvious CDN win |
| Search / Discover APIs (e.g. trending) | JSON changes slowly → less load on API boxes |

**Don’t** cache highly dynamic stuff (login, per-user auth) on the CDN.

```
  Cache:   funny-cat.gif , GET /trending
  Don't:   /login , /me/settings  (user-specific / secret)
```

## Feature 1 — Origin Shield (multi-layer cache)

Viral GIF in one country → **hundreds of edges** miss at once → all stampede origin → origin melts.

```
  WITHOUT shield:                    WITH origin shield:

  Edge1 ─┐                           Edge1 ─┐
  Edge2 ─┼──► Origin 💥              Edge2 ─┼──► Shield ──► Origin
  Edge3 ─┘   (stampede)              Edge3 ─┘      │
                                                   └── Shield has its own cache
                                                       only shields hit origin
```

Shields have their own cache. Only shields talk to origin on miss → **fewer origin requests**. Same idea as “one request refills cache, others wait.”

## Feature 2 — Route-specific TTL

Not one TTL for everything.

| Example | TTL idea |
|---------|----------|
| Actual GIF file | Long (content-addressed / rarely changes) |
| `/trending` API | Shorter (hours until the next ranking job) |

```
  /media/*.gif     TTL = days/weeks
  /v1/trending     TTL = hours
```

## Feature 3 — Response-driven TTL

Origin sets `Cache-Control: max-age` / `s-maxage`. The CDN honors it. Backend decides freshness **per response**, not only per URL pattern.

```
  Origin response:
    Cache-Control: s-maxage=3600
         │
         ▼
  CDN: "I'll keep this for 1 hour"
```

## Feature 4 — Surrogate keys (tag + bulk purge)

Tag each cached object. Purge by **tag**, not only by exact URL.

```
  Cached objects:
    gif-X.bin          tags: [gif:X]
    /search?q=cats     tags: [gif:X, query:cats]
    /trending          tags: [gif:X, ranking]

  Purge tag gif:X  →  all three leave the cache at once
```

Examples:
- GIF deleted → purge everything tagged with **GIF X** (including API responses that listed it)  
- B2B customer revoked → purge by **API key**  
- Ranking refresh → purge search caches for a **query word**  

## Bottom line

CDN isn’t “only static files.” At Giphy scale: **edge + shields + flexible TTLs + tagged purge** keep origin alive and UX fast worldwide.
