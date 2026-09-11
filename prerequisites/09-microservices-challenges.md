# 9. 10 Challenges adopting Microservices

[Video](https://www.youtube.com/watch?v=yTSq6hJFmUg) · Arpit Bhayani

## Remember this

> Microservices help — but they bring **10 hard problems**.  
> Short list: manage many services, watch them, find them, secure them, configure them, hard to go back, stop cascades, hard testing, plan for failure, messy dependencies.

## The story

Splitting a monolith into microservices feels like turning one big family house into a neighborhood of cottages. Each cottage can renovate on its own schedule — great. Suddenly you need street signs (service discovery), a night watch (monitoring and tracing), keys between cottages (service-to-service auth), and a shared utilities office (config and secrets).

One cottage’s leaky pipe can flood the block if every request waits on the next (cascade failures). Testing “does dinner work?” means spinning up half the neighborhood. And once everyone’s speaking different dialects and storing stuff in different sheds, moving back into one house is almost fantasy.

The 10 challenges aren’t reasons to never split — they’re the bill you should budget before you buy the buzzword.

## What this is about

Splitting a monolith is sold as “independent teams and scale.” The bill is **operational**: discovery, auth, tracing, configs, testing 40 services.

This video lists **10 challenges** so you don’t adopt microservices for the buzzword. Use it as a checklist before you split.

## From one box to many

```
  BEFORE (monolith)              AFTER (microservices)

  ┌──────────────────┐           ┌────┐ ┌────┐ ┌────┐
  │  one deployable  │    →      │ A  │ │ B  │ │ C  │ …
  │  one DB, one log │           └──┬─┘ └──┬─┘ └──┬─┘
  └──────────────────┘              │      │      │
                                    └──────┼──────┘
                                           ▼
                              discovery · auth · tracing · configs
```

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

```
  Challenge 2 — one user click, many hops:

  Browser → API → Orders → Inventory → Payments → Notify
              │       │         │          │
              └───────┴─────────┴──────────┘
                 need ONE trace id across all logs
```

## Quick extras

**How to find services:** registry (Consul/etcd) · load balancer DNS · service mesh (Istio/Linkerd).

```
  Service A                    "where's B?"
      │                              │
      ▼                              ▼
  Registry / DNS / Mesh  ──►  B's current IPs (50 pods)
```

**3 dependency traps:**
1. Calling other services **live** (sync) for every request  
2. Sharing **common libraries** that force lockstep deploys  
3. Needing another team’s **data** (shared DB)

```
  Trap 1:  A → B → C → D   (if D is slow, whole chain waits)
  Trap 2:  common-lib v2 forces A,B,C to redeploy together
  Trap 3:  A SELECTs from B's tables  (coupling is back)
```

## Bottom line

Don’t split for fashion. Budget **ops, security, and org change** — not just new repos.
