# Understanding Proxy, Forward Proxy, and Reverse Proxy

[Video](https://www.youtube.com/watch?v=HrG0MHkSsCA) · ~10 min · Arpit Bhayani

## Remember this

> **Proxy** = machine(s) sitting **between** two sides.  
> **Forward proxy** = sits with the **clients** — hides *who* is calling (college/corp proxy, ISP blocks).  
> **Reverse proxy** = sits in front of **servers** — hides *how many* backends (LB, API gateway, cache).  
> **DB proxy** (e.g. ProxySQL) = reverse-proxy idea for SQL: pool, route shards, cache queries.

## The story

A proxy is a middleman in the hallway between you and the kitchen.

**Forward proxy:** the school/office gate. You don’t walk onto the internet as yourself — everyone exits through one door. Outside sites only see the gate’s face. The school can ban torrents, cache Java docs, and (oops) if LinkedIn rate-limits that one shared IP, the whole campus loses LinkedIn.

**Reverse proxy:** the restaurant host stand. Guests only know the front door. Behind it: five kitchens, route by dish (`/auth` vs `/payments`), balance load, cache a hot blog page. Add or remove cooks — guests still ring the same doorbell.

Same word “proxy,” opposite who gets hidden.

## What this is about

Anything between A and B that forwards traffic — usually to hide complexity, untrusted networks, or both. Two main placements: near clients (**forward**) vs near servers (**reverse**). DB proxies are the reverse pattern for databases.

## Forward proxy (protect / control clients)

```
  [You] [You] [You]
        \  |  /
         ▼▼▼
    ┌─────────────┐
    │ Forward     │  ← outside only sees this IP
    │ proxy       │
    └──────┬──────┘
           ▼
      Internet / SaaS
```

| Why | Example |
|-----|---------|
| Hide client identity | Outside sees proxy IP, not your laptop |
| Policy / filtering | Block torrents, TikTok; Walmart whitelist of sites |
| Shared cache | College proxy cached JavaDocs when net was slow |

Story from the video: scraping LinkedIn from campus → LinkedIn blocked the **proxy** IP → **whole college** LinkedIn died, not just the scraper.

## Reverse proxy (hide / shape servers)

```
           Clients
              │
              ▼
       ┌──────────────┐
       │ Reverse      │  single entry (LB / gateway)
       │ proxy        │
       └──────┬───────┘
         ┌────┼────┐
         ▼    ▼    ▼
       Svc1  Svc2  Svc3
```

| Why | Example |
|-----|---------|
| Load balancing | Nginx / HAProxy pick a healthy app box |
| Routing | API gateway: `/auth` → auth svc, `/payments` → payments |
| Caching | Serve a hot static/blog response without hitting origin |
| Elasticity | Scale 5→15 servers; clients still hit one hostname |

**Forward** abstracts **clients** from the outside world.  
**Reverse** abstracts **downstream** topology from clients.

## Database proxies

Same reverse idea for MySQL/etc. (e.g. **ProxySQL**):

- Accept many app connections → **pool** fewer real DB connections  
- Route to the right shard / replica  
- Optionally **cache** repeated query results  
- Hide topology (3 nodes → 5 nodes; apps still talk to one proxy endpoint)

Related: [GitHub outage / ProxySQL](./07-github-outage-db-production.md), [connection pool prototype](../prototypes/01-connection-pool/).

## Bottom line

**Forward** = clients hide behind one door (security, policy, cache).  
**Reverse** = servers hide behind one door (LB, routing, cache, scale).  
**DB proxy** = reverse proxy for SQL.
