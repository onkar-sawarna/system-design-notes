# What is a CDN?

[Cloudflare Learning](https://www.cloudflare.com/en-in/learning/cdn/what-is-a-cdn/)

## Remember this

> CDN = **geo-distributed cache** between user and **origin**.  
> Serve HTML/JS/CSS/images/video from an **edge** near the user.  
> Not a host — origin still holds the truth. CDN makes delivery **faster, cheaper, more reliable, safer**.

## What this is about

A **Content Delivery Network** is a fleet of servers around the world that keep **copies** of your website’s files close to users. Your **origin** (S3, your API, your VM) still stores the real files. The CDN sits in front: if the nearest **edge** already has the file, the user never waits for a trip across the ocean.

See the production version of this idea in [Giphy’s CDN](../case-studies/01-giphy-cdn.md).

## How a request flows

```
User → nearest Edge
         → HIT  → serve cached copy (fast)
         → MISS → fetch Origin → store on edge → serve
```

The edge is a **reverse proxy + cache**. Hit ratio = hits / (hits + misses). Higher is better, but **which city** you served from also matters.

## Why edges sit at IXPs

**Internet Exchange Points** are buildings where ISPs plug into each other. CDN boxes there mean fewer hops, cheaper transit, lower latency than hauling every GIF from one region.

## What it actually buys you

| Goal | How |
|------|-----|
| **Speed** | Fewer kilometers of fiber; a hit skips origin RTT |
| **Cost** | Most requests never touch origin → less origin bandwidth |
| **Reliability** | Many PoPs (points of presence); one region down ≠ whole site |
| **Security** | Absorb DDoS at the edge; origin IP stays less exposed |

## Caching details

- Copies live until **TTL** (`Cache-Control: max-age`, `s-maxage`) expires  
- Cloudflare (and others) use **Anycast**: same IP, packet goes to nearest PoP (same idea as DNS roots)  
- **Don’t** cache personalized / auth responses (`private`, `Set-Cookie`, `Authorization`) like you cache a logo  

## vs origin hosting

A CDN **does not replace** your server or object store. Origin **creates and stores**; the CDN **distributes copies**.

## Bottom line

Put a worldwide cache in front of origin so users aren’t fetching JS and images from one far-away box.
