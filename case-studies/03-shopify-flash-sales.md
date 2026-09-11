# Flash Sale Engineering (Shopify)

[Video](https://www.youtube.com/watch?v=-I4tIudkArY) · Emil Stolarsky (Shopify) · [Slides](https://speakerdeck.com/es/flash-sale-engineering)  
Companion: [Part I](https://shopify.engineering/surviving-flashes-of-high-write-traffic-using-scriptable-load-balancers-part-i) · [Part II](https://shopify.engineering/surviving-flashes-of-high-write-traffic-using-scriptable-load-balancers-part-ii)

## Remember this

> Flash sale = **burst + write-heavy** (checkout). Cache alone won’t save you.  
> Protect the app at the **edge** (Nginx + Lua / OpenResty) — don’t open-heart-surgery the Rails core.  
> **Leaky bucket** = only N checkouts per window; extras get a “you’re in line” page.  
> Fairness: signed cookie stores **when you joined**; a moving **lag threshold** lets early arrivals through first — **no shared queue DB**.  
> You can’t build infinite write capacity → learn **backpressure** (throttle or queue).

## The story

A flash sale is Black Friday stuffed into one checkout button.
Browsing a product page can be cached. Buying cannot —
every cart and payment is a write storm into MySQL.
A CDN in front is like putting a velvet rope outside a club
while everyone still has to squeeze through one cashier.

Shopify’s move: don’t rewrite the whole Rails heart mid-panic.
Put a bouncer at the edge (Nginx + Lua). Only N checkouts per window get through;
everyone else sees “you’re in line.” Fairness isn’t a giant shared queue DB —
a signed cookie remembers *when you joined*, and a moving lag threshold
lets early arrivals through first. You can’t hire infinite cashiers forever,
so you learn backpressure: throttle or queue, or the store melts on Twitter.

## What this is about

Shopify hosts many stores. Merchants run **flash sales** (limited stock or time) — Black Friday energy online, sometimes weekly (sneakers, cosmetics, Super Bowl ads). Traffic can jump ~**10×**, and it’s **checkout-driven** (MySQL writes), so a CDN/cache in front doesn’t absorb it. Failures go viral on Twitter fast.

This talk is how they survived that without always running peak capacity 24/7.

## Why it’s hard

| Factor | Why it hurts |
|--------|----------------|
| Write-heavy | Cart → checkout → payment = constant MySQL writes |
| Spiky | Short bursts; over-provisioning forever is expensive |
| High-profile | Social blast → angry public if site dies |
| Not cacheable | Hot path is “buy now,” not “read a page” |

```
  Browse (cacheable-ish)     Checkout (NOT cacheable)
  User → CDN → MySQL/cache   User → … → MySQL WRITES
                                    ▲
                                    └── this is what melts
```

Typical Shopify path (simplified): browse (MySQL/Memcache) → cart in **Redis** → checkout writes **MySQL** → background jobs for payment.

## Tool: scriptable edge (Nginx + OpenResty)

**Nginx** = reverse proxy / LB (event loop, very fast).  
**OpenResty** = Nginx + **Lua** so they can script request flow at the load balancer.

```
  Users
    │
    ▼
  ┌─────────────────────┐
  │ Nginx + Lua (edge)  │  ← throttle / queue / cookies here
  └──────────┬──────────┘
             ▼
        Rails / MySQL
```

Impact: a small edge team can add routing, caching, logging, **throttling** without rewriting the whole Rails monolith.

## v1 — leaky bucket throttle (unfair)

Idea: platform must give **backpressure** — “I’m full, come back.”

```
  Checkouts per window:

  Capacity N=3:  [✓][✓][✓]  ← allowed through
                 [wait][wait][wait]…  ← throttle page (poll until room)
```

1. Each LB allows only **N checkouts per period** (leaky bucket).  
2. Over limit → serve a **queue/throttle page** (cached at edge).  
3. Page polls (JS / meta-refresh) until capacity opens.  
4. Once through → **signed cookie** = skip throttle for that session.

**UX problem:** latecomer can get lucky and pass while someone waiting 29 minutes is still stuck. Not first-come-first-served → customers furious.

```
  Unfair v1:

  Arrived 10:00  ── still waiting ──
  Arrived 10:29  ── lucky slot ──► checkout  (rage)
```

## v2 — fair queue without a shared store

They wanted: **first in line ≈ first to checkout**, but **no Redis/DB queue** (new SPOF under peak load, multi-DC pain).

**Trick (mostly stateless across LBs):**

```
  1. First checkout hit → signed cookie with ARRIVAL TIME
  2. Each LB keeps a "now serving" lag threshold (like ticket #42)
  3. cookie time ≤ threshold  →  HIGH priority → may enter leaky bucket
  4. cookie time >  threshold  →  LOW priority  → stay on wait page
  5. Feedback loop moves threshold so ~exactly N high-priority
     requests hit the app (PID-style; LBs stay roughly aligned)
```

```
  User checkout
      │
      ▼
  Nginx / Lua
      │
      ├─ cookie time AFTER lag threshold? ──► wait page (poll)
      │
      └─ cookie time EARLY enough?
              │
              ▼
         leaky bucket
              ├─ room? ──► Rails / MySQL + skip-throttle cookie
              └─ full?  ──► wait page
```

Capacity is set as **platform limit ÷ number of LBs** (each LB has its own local bucket).

Result: p95 wait dropped from ~sale length to a few minutes on a 30–40 min sale.

## Lessons

- Optimize queries first — then accept you’ll still need **admission control**.  
- Solve flash-sale pain **early**; it surfaces scaling issues before organic growth does.  
- Same pattern helps any **write burst** (celebrity tweet, game launch, big event).  
- Prefer simplest resilient design (edge Lua) over a perfect distributed queue if the simple path works.

## Bottom line

Flash sales kill write paths. Shopify’s answer: **edge backpressure** (leaky bucket) + **fair virtual queue** (arrival cookie + moving threshold) so MySQL survives and early shoppers aren’t cheated — without a central queue store.
