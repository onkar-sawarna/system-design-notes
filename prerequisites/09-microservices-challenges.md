# 9. 10 Challenges adopting Microservices

[Video](https://www.youtube.com/watch?v=yTSq6hJFmUg) · Arpit Bhayani

## Remember this

> Microservices help — but they bring **10 hard problems**.  
> Short list: manage many services, watch them, find them, secure them, configure them, hard to go back, stop cascades, hard testing, plan for failure, messy dependencies.

## What this is about

Splitting a monolith is sold as “independent teams and scale.” The bill is **operational**: discovery, auth, tracing, configs, testing 40 services. This video lists **10 challenges** so you don’t adopt microservices for the buzzword. Use it as a checklist before you split.

## The 10 challenges (plain words)

| # | Challenge | What it means |
|---|-----------|----------------|
| 1 | Managing services | Too many nano-services, or one leftover “macro” blob |
| 2 | Monitoring & logs | Metrics plus **distributed tracing** (one request across 8 hops) |
| 3 | Service discovery | How does A find B’s IP when B has 50 pods? |
| 4 | Auth | Service-to-service identity, not just user login |
| 5 | Config | Secrets not in git; one way to ship config |
| 6 | No going back | After many languages/DBs, a monolith rewrite is almost impossible |
| 7 | Fault tolerance | One timeout shouldn’t take down checkout |
| 8 | Testing | Full E2E needs a zoo of services |
| 9 | Design for failure | Timeouts, retries, fallbacks as defaults |
| 10 | Dependencies | Sync chains, shared libraries, shared data recreate the monolith |

## Quick extras

**How to find services:** registry (Consul/etcd) · load balancer DNS · service mesh (Istio/Linkerd).

**3 dependency traps:**
1. Calling other services **live** (sync) for every request  
2. Sharing **common libraries** that force lockstep deploys  
3. Needing another team’s **data** (shared DB)

## Bottom line

Don’t split for fashion. Budget **ops, security, and org change** — not just new repos.
