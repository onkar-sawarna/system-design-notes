# How Giphy uses CDN to serve 10B GIFs/day

[Video](https://www.youtube.com/watch?v=-bo7oVejgRM) · ~16 min · Arpit Bhayani

## Remember this

> CDN = **geo-distributed cache** between user and origin.  
> Giphy caches **media + some APIs** (search/trending), not auth.  
> Smart bits: **route TTL**, **response TTL (max-age)**, **origin shield**, **surrogate keys** (tag → purge groups).

## What this is about

Giphy serves on the order of **10 billion GIFs a day**. Those files are large; if every phone fetched them from **one** origin (S3/API in one region), latency and origin cost would explode. They put a **CDN** (Fastly) in front: copies of GIFs (and some JSON APIs) live on **edge** servers near users.

This is the applied version of [what a CDN is](../networking/02-what-is-a-cdn.md). The interesting bits are **how they expire and purge** at this scale.

## What a CDN is (quick)

```
User → nearest Edge → (hit) response
                    → (miss) Origin → cache on edge → response
```

- Edges worldwide → low latency for fat media  
- Origin = S3 / API = source of truth  

## What they cache

| Cache | Why |
|-------|-----|
| GIFs / images / video | Heavy files; obvious CDN win |
| Search / Discover APIs (e.g. trending) | JSON changes slowly → less load on API boxes |

**Don’t** cache highly dynamic stuff (login, per-user auth) on the CDN.

## Feature 1 — Origin Shield (multi-layer cache)

Viral GIF in one country → **hundreds of edges** miss at once → all stampede origin → origin melts.

```
Many Edges → few Shield nodes → Origin
```

Shields have their own cache. Only shields talk to origin on miss → **fewer origin requests**. Same idea as “one request refills cache, others wait.”

## Feature 2 — Route-specific TTL

Not one TTL for everything.

| Example | TTL idea |
|---------|----------|
| Actual GIF file | Long (content-addressed / rarely changes) |
| `/trending` API | Shorter (hours until the next ranking job) |

## Feature 3 — Response-driven TTL

Origin sets `Cache-Control: max-age` / `s-maxage`. The CDN honors it. Backend decides freshness **per response**, not only per URL pattern.

## Feature 4 — Surrogate keys (tag + bulk purge)

Tag each cached object. Purge by **tag**, not only by exact URL.

Examples:
- GIF deleted → purge everything tagged with **GIF X** (including API responses that listed it)  
- B2B customer revoked → purge by **API key**  
- Ranking refresh → purge search caches for a **query word**  

## Bottom line

CDN isn’t “only static files.” At Giphy scale: **edge + shields + flexible TTLs + tagged purge** keep origin alive and UX fast worldwide.
