# How DNS really works (and how it scales)

[Video](https://www.youtube.com/watch?v=g_gKI2HCElk) · ~16 min · Arpit Bhayani

## Remember this

> Browser needs an **IP**, not a name.  
> **Resolver** (router / ISP / 8.8.8.8) walks: **Root → TLD (.com) → Authoritative (your zone)** → A/CNAME.  
> **13 roots ≠ 13 machines** — same IP, many places via **Anycast** (nearest wins).  
> Heavy **caching** (browser, OS, resolver) so roots aren’t hit every time. Central phone book = impossible; DNS is **decentralized**.

## What this is about

Humans type `www.google.com`. Computers connect with **IP addresses**. **DNS** (Domain Name System) is the internet’s distributed phone book: name → IP (and other records). This video is how that lookup actually walks the hierarchy, and why it still works at internet scale (hint: not one giant database).

## Why DNS exists

Browser needs an IP to open TCP/TLS. Somewhere a **zone** (e.g. Route 53 hosted zone for `google.com`) holds records: `www` → A/AAAA or CNAME. **Authoritative name servers** (`ns1…`) own that zone and answer for it.

## Why not one giant database?

Billions of names, enormous QPS, every country. One DB would not scale, would be a single point of failure, and nobody could agree who edits it. If it died, the internet would die. So: **no machine knows every name**.

## Who does the lookup? Resolver

Your machine asks a **recursive resolver**:
- Home router (often `192.168.0.1`)  
- ISP resolver  
- Public: Google `8.8.8.8`, Cloudflare `1.1.1.1`  

The resolver caches. On a miss it does the walk below and returns the IP to you.

## Resolution walk (cold cache)

```
You → Resolver
       → Root NS     → “ask the .com TLD servers”
       → TLD NS      → “ask google.com’s name servers”
       → Auth NS     → “www = this IP”
You ← IP ← Resolver
Then: TCP/HTTPS to that IP (often a load balancer)
```

Root knows where **TLDs** live (`.com`, `.org`, `.in`). TLD knows which NS owns `google.com`. That NS has the actual records.

## How roots “scale infinitely”

- There are **13 root identities** (`a.root-servers.net` … `m`) = **13 well-known IPs** (Verisign, USC, NASA, …).  
- **Not** 13 computers. Hundreds of machines worldwide **advertise the same IP** (**Anycast**).  
- Your packet is routed to the **nearest** advertiser.

Same trick CDNs and big LBs use for “one IP, many cities.”

## Caching (why it’s fast day-to-day)

Browser, OS, and resolver cache answers (and often TLD NS IPs). **TTL** says how long. Most lookups never touch the root.

## Bottom line

DNS = decentralized phone book + resolver walk + anycast roots + caches. Names stay human; the system still scales.
