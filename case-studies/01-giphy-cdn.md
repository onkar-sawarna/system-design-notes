# How Giphy uses CDN to serve 10B GIFs/day

[Video](https://www.youtube.com/watch?v=-bo7oVejgRM) · ~16 min · Arpit Bhayani

## Remember this

> CDN = **geo-distributed cache** between user and origin.  
> Giphy caches **media + some APIs** (search/trending), not auth.  
> Smart bits: **route TTL**, **response TTL (max-age)**, **origin shield**, **surrogate keys** (tag → purge groups).

## What a CDN is

```
User → nearest Edge → (hit) response
                    → (miss) Origin → cache on edge → response
```

- Edge servers all over the world → **low latency** (big GIFs/videos hurt without this)  
- Origin = S3 / API / whatever stores truth  

Giphy uses **Fastly**.

## What they cache

| Cache | Why |
|-------|-----|
| GIFs / images / video | Heavy files; obvious CDN win |
| Search / Discover APIs (e.g. trending) | Responses change slowly → less load on API servers |

**Don’t** cache highly dynamic stuff (e.g. auth) on CDN.

## Feature 1 — Origin Shield (multi-layer cache)

Problem: viral content in a region → **many edge servers** all miss → all hit origin → origin melts.

```
Many Edges → few Shield nodes → Origin
```

Shield has its own cache. Only shields talk to origin on miss → **fewer origin requests**.

## Feature 2 — Route-specific TTL

Not one TTL for everything.

| Example | TTL idea |
|---------|----------|
| Actual GIF file | Longer |
| `/trending` API | Shorter (hours until next ranking job) |

## Feature 3 — Response-driven TTL

Origin sets headers like **`max-age` / `s-maxage`** → CDN caches that response for that long.  
Backend decides freshness per response.

## Feature 4 — Surrogate keys (tag + bulk purge)

Tag cached objects. Purge by tag, not only by exact URL.

Examples:
- Purge everything that contains **GIF X** (GIF deleted → kill API caches that still list it)  
- Purge all caches for an **API key** (B2B customer)  
- Purge search caches for a **query word** (ranking refresh)  

## Bottom line

CDN isn’t “only static files.”  
At Giphy scale: **edge cache + shields + flexible TTLs + smart invalidation** keep origin alive and UX fast worldwide.
