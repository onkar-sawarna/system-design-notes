# How DNS really works (and how it scales)

[Video](https://www.youtube.com/watch?v=g_gKI2HCElk) · ~16 min · Arpit Bhayani

## Remember this

> Browser needs an **IP**, not a name.  
> **Resolver** (router / ISP / 8.8.8.8) walks: **Root → TLD (.com) → Authoritative (your zone)** → A/CNAME.  
> **13 roots ≠ 13 machines** — same IP, many places via **Anycast** (nearest wins).  
> Heavy **caching** (browser, OS, resolver) so roots aren’t hit every time. Central phone book = impossible; DNS is **decentralized**.

## The story

You know your friend as “Maya at Google,” but the courier only understands street numbers (IPs).
You don’t own a book of every name on Earth — that book would be a single point of failure
and nobody could agree who edits it. So the internet uses a hierarchy of smaller books.

You ask a helper (**resolver** — your router, ISP, or 8.8.8.8). On a cold day the helper
asks the **root** desk: “Where do I look up `.com` names?” Root points at the **TLD** desk.
The `.com` desk points at Google’s own **authoritative** receptionist, who finally says
“`www` is this IP.” Then your browser dials that IP.

Why it still scales: those thirteen famous root “addresses” aren’t thirteen lonely computers —
hundreds of machines worldwide advertise the same IP (**anycast**), and your packet hits the nearest.
And almost every day you never climb the whole ladder: browser, OS, and resolver **cache** answers
until the TTL expires. Names stay human; the phone book stays decentralized.

## What this is about

Humans type `www.google.com`. Computers connect with **IP addresses**. **DNS** (Domain Name System) is the internet’s distributed phone book: name → IP (and other records). This video is how that lookup actually walks the hierarchy, and why it still works at internet scale (hint: not one giant database).

Everyday picture: you don’t know a friend’s street number, so you ask a helper who asks a national directory, then a city directory, then the building receptionist — and everyone caches the answer so they don’t redo the whole walk next time.

## Why DNS exists

Browser needs an IP to open TCP/TLS. Somewhere a **zone** (e.g. Route 53 hosted zone for `google.com`) holds records: `www` → A/AAAA or CNAME. **Authoritative name servers** (`ns1…`) own that zone and answer for it.

```
  You type:  www.google.com
  Browser needs:  142.250.x.x  (an IP)
         │
         └── DNS is the lookup in between
```

## Why not one giant database?

Billions of names, enormous QPS, every country. One DB would not scale, would be a single point of failure, and nobody could agree who edits it. If it died, the internet would die. So: **no machine knows every name**.

```
  ❌ one mega phone book          ✓ hierarchy of smaller books
  ─────────────────────           ────────────────────────────
  [ ALL NAMES ON EARTH ]          Root → ".com" → "google.com"
         SPOF 💥                  each layer knows less, owns more
```

## Who does the lookup? Resolver

Your machine asks a **recursive resolver**:
- Home router (often `192.168.0.1`)  
- ISP resolver  
- Public: Google `8.8.8.8`, Cloudflare `1.1.1.1`  

The resolver caches. On a miss it does the walk below and returns the IP to you.

## Resolution walk (cold cache)

```
  You / Browser
       │  "what's the IP for www.google.com?"
       ▼
  ┌─────────────┐
  │  Resolver   │  (ISP / 8.8.8.8 / 1.1.1.1)
  └──┬───┬───┬──┘
     │   │   │
     │   │   │  1) ask Root
     │   │   └──────────────────► Root NS
     │   │                        "I don't know google —
     │   │                         ask the .com TLD servers"
     │   │
     │   │  2) ask TLD
     │   └──────────────────────► .com TLD NS
     │                            "ask google.com's name servers
     │                             (ns1, ns2, …)"
     │
     │  3) ask Authoritative
     └──────────────────────────► google.com Auth NS
                                  "www = this IP (A/AAAA)
                                   or CNAME → …"

  You ◄──── IP ◄──── Resolver
       then: TCP/HTTPS to that IP (often a load balancer)
```

Root knows where **TLDs** live (`.com`, `.org`, `.in`). TLD knows which NS owns `google.com`. That NS has the actual records.

## How roots “scale infinitely”

- There are **13 root identities** (`a.root-servers.net` … `m`) = **13 well-known IPs** (Verisign, USC, NASA, …).  
- **Not** 13 computers. Hundreds of machines worldwide **advertise the same IP** (**Anycast**).  
- Your packet is routed to the **nearest** advertiser.

```
  Same root IP 198.41.0.4 advertised in many cities:

       NYC ●─────┐
       LON ●─────┼── anycast → packet hits NEAREST site
       TYO ●─────┘

  You in Mumbai → Mumbai root instance (not Virginia)
```

Same trick CDNs and big LBs use for “one IP, many cities.”

## Caching (why it’s fast day-to-day)

Browser, OS, and resolver cache answers (and often TLD NS IPs). **TTL** says how long. Most lookups never touch the root.

```
  Hot path (cached):

  Browser cache ──hit?──► done
       │ miss
       ▼
  OS cache ──hit?──► done
       │ miss
       ▼
  Resolver cache ──hit?──► done
       │ miss
       ▼
  full Root → TLD → Auth walk
```

## Bottom line

DNS = decentralized phone book + resolver walk + anycast roots + caches. Names stay human; the system still scales.
