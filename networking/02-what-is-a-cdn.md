# What is a CDN?

[Cloudflare Learning](https://www.cloudflare.com/en-in/learning/cdn/what-is-a-cdn/)

## Remember this

> CDN = **geo-distributed cache** between user and **origin**.  
> Serve HTML/JS/CSS/images/video from an **edge** near the user.  
> Not a host — origin still holds the truth. CDN makes delivery **faster, cheaper, more reliable, safer**.

## The story

Imagine one central warehouse in Virginia that sells a popular snack the whole world wants.
If every customer in Mumbai drives across the ocean for each bag, it’s slow, expensive,
and one flood at the warehouse takes everyone down.

A CDN is a chain of **corner shops (edge PoPs)** near the customers. The warehouse (**origin**)
still makes and stores the real product. The corner shop keeps a copy. When you walk in:
**hit** — they hand you the snack immediately; **miss** — they phone the warehouse, stock a copy,
then serve you. Next Mumbai customer is fast.

Put those shops where ISPs already meet (IXPs) so fewer hops and cheaper transit.
You get speed (shorter fiber), cost (most requests never touch origin), reliability
(one region down ≠ whole brand gone), and some security (attacks hit the shops first).
Just don’t stock personalized “my account” pages like you stock a logo — those stay private at origin.
The CDN distributes copies; it does not replace the source of truth.

## What this is about

A **Content Delivery Network** is a fleet of servers around the world that keep **copies** of your website’s files close to users. Your **origin** (S3, your API, your VM) still stores the real files. The CDN sits in front: if the nearest **edge** already has the file, the user never waits for a trip across the ocean.

Everyday picture: instead of everyone driving to one central warehouse for a popular snack, corner shops stock copies. The warehouse (origin) still makes / stores the product; the corner shops (edges) hand it out fast.

See the production version of this idea in [Giphy’s CDN](../case-studies/01-giphy-cdn.md).

## How a request flows

```
  User (Mumbai)
       │
       ▼
  ┌─────────────────┐
  │ Nearest Edge    │  (PoP / reverse proxy + cache)
  │ e.g. Mumbai PoP │
  └────────┬────────┘
           │
     ┌─────┴─────┐
     │           │
   HIT         MISS
     │           │
     ▼           ▼
  serve      fetch from Origin
  cached     (S3 / your server)
  copy           │
  (fast)         ▼
             store on edge
                 │
                 ▼
              serve user

  HIT:  User ──► Edge ──► User          (ocean skipped)
  MISS: User ──► Edge ──► Origin ──► Edge ──► User
```

The edge is a **reverse proxy + cache**. Hit ratio = hits / (hits + misses). Higher is better, but **which city** you served from also matters.

```
  WITHOUT CDN                         WITH CDN
  ───────────                         ────────
  User (IN) ════ long haul ═══►       User (IN) ──► Edge (IN) ✓
                Origin (US)                         │ miss only
                                                    ▼
                                              Origin (US)
```

## Why edges sit at IXPs

**Internet Exchange Points** are buildings where ISPs plug into each other. CDN boxes there mean fewer hops, cheaper transit, lower latency than hauling every GIF from one region.

```
  ISP A ──┐
  ISP B ──┼── IXP building ── CDN cache nearby
  ISP C ──┘
       fewer hops than "all traffic via far origin"
```

## What it actually buys you

| Goal | How (plain) |
|------|-------------|
| **Speed** | Fewer kilometers of fiber; a hit skips origin RTT |
| **Cost** | Most requests never touch origin → less origin bandwidth |
| **Reliability** | Many PoPs (points of presence); one region down ≠ whole site |
| **Security** | Absorb DDoS at the edge; origin IP stays less exposed |

## Caching details

- Copies live until **TTL** (`Cache-Control: max-age`, `s-maxage`) expires  
- Cloudflare (and others) use **Anycast**: same IP, packet goes to nearest PoP (same idea as DNS roots)  
- **Don’t** cache personalized / auth responses (`private`, `Set-Cookie`, `Authorization`) like you cache a logo  

```
  Cache this:  logo.png, app.js, homepage HTML (public)
  Don't:       /account, responses with Set-Cookie / Authorization
```

## vs origin hosting

A CDN **does not replace** your server or object store. Origin **creates and stores**; the CDN **distributes copies**.

```
  Origin = source of truth
  CDN    = worldwide photocopier + delivery desk
```

## Bottom line

Put a worldwide cache in front of origin so users aren’t fetching JS and images from one far-away box.
