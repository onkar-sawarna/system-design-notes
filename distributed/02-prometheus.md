# Prometheus overview

[Docs](https://prometheus.io/docs/introduction/overview/) · Prometheus

## Remember this

> Prometheus = **pull** metrics over HTTP, store as **time series** (name + labels + timestamp).  
> One server is **autonomous** — no distributed DB required. That’s why you still trust it during an outage.  
> Great for “is the system sick?” **Not** for 100% accurate billing.

## The story

Picture a clinic that doesn’t wait for patients to call when they feel sick.
Instead, a nurse walks a fixed route every minute: take pulse, temperature, blood pressure,
write them on a chart with the time, and page the doctor if something looks wrong for long enough.

Your servers are the patients. Each one hangs a clipboard on the door (`/metrics`) with numbers
like “requests per second” and “errors today.” Prometheus is that nurse: it **pulls** the clipboard
on a schedule, stores the history as time series, and graphs how vitals changed.
When a short-lived batch job would leave before the nurse arrives, it drops a note at the
Pushgateway desk instead.

Why local charts matter: during a hospital blackout you still want the ward clipboard —
not a shared filing system that might also be down. And you use this for “are we sick?”
not for “bill every pill perfectly.” Missing one nurse visit is annoying for ops;
missing one pill count is a wrong invoice. Different job, different tool.

## What this is about

**Prometheus** is an open-source **monitoring and alerting** toolkit (born at SoundCloud, now a CNCF project like Kubernetes).

Everyday picture: a clinic that **visits** each machine on a schedule, writes down vitals (pulse, fever, error rate), graphs the history, and pages you when something looks wrong. It does **not** wait for machines to call in (except short-lived jobs via Pushgateway).

Your apps expose numbers at `/metrics`. Prometheus **scrapes** (pulls) those endpoints on a timer and stores them as **time series**: how a number changed over time.

You graph it (often in Grafana) and fire alerts (“error rate > 5% for 5 minutes”). It is the system you still want **up during an outage**, so each Prometheus server stores data **locally** and does not depend on a shared database.

Same pull idea as health checks in [heartbeats](./01-heartbeats.md).

## What it stores

A **metric** is a number: request latency, open DB connections, QPS, CPU.

Each series looks like:

```
http_requests_total{status="500", path="/pay"}  @ timestamp → value
                 └──── labels (dimensions) ────┘
```

**Labels** (`status`, `path`) make the model multi-dimensional — slice the same counter many ways. **PromQL** is the query language (“rate of 500s on /pay over 5m”).

```
  time ──────────────────────────────────────────►
  value
    │     ·
    │   ·   ·  ·
    │ ·         · ··
    └────────────────  one time series
```

Example: site is slow. If `request_count` is huge, you scale out. If it isn’t, look at DB latency instead of blindly adding servers.

## How the pieces fit

```
  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐
  │ Your app    │  │ Node        │  │ Short-lived │
  │ /metrics    │  │ Exporter    │  │ batch job   │
  └──────┬──────┘  └──────┬──────┘  └──────┬──────┘
         │ scrape         │ scrape         │ push
         │                │                ▼
         │                │         ┌─────────────┐
         │                │         │ Pushgateway │
         │                │         └──────┬──────┘
         ▼                ▼                │
  ┌────────────────────────────────────────┴──────┐
  │              Prometheus server                 │
  │   scrape → local TSDB → evaluate rules         │
  └───┬───────────────────────────────┬────────────┘
      │                               │
      ▼                               ▼
  ┌─────────┐                   ┌──────────────┐
  │ Grafana │  graphs           │ Alertmanager │ → Slack / PagerDuty
  └─────────┘                   └──────────────┘
```

| Piece | Role (plain) |
|-------|----------------|
| **Prometheus server** | Scrape + store on local disk + evaluate rules |
| **Client libraries** | Instrument your app (`/metrics`) |
| **Exporters** | Translate other systems into Prometheus format (Node Exporter for Linux, HAProxy, …) |
| **Pushgateway** | Batch jobs that die before the next scrape can push here |
| **Alertmanager** | Deduplicate, group, route pages (Slack, PagerDuty) |

Most components are Go static binaries — easy to run.

## Features that matter

- Default **pull** over HTTP (push only via gateway) — Prometheus comes to you  
- Targets from **service discovery** (Kubernetes) or a static list  
- **PromQL**, Grafana, built-in expression browser  
- Recording rules (precompute expensive queries) + alerting rules  

## When it fits / doesn’t

| Fits | Doesn’t |
|------|---------|
| Numeric time series, machines, microservices | Per-request **billing**, legal “every event perfectly” |
| Diagnose during outage (server stands alone) | Infinite retention / warehouse-scale analytics (use remote write + long-term store) |

```
  Ops question: "are we sick?"     Billing: "exact count forever?"
  ─────────────────────────────    ────────────────────────────────
  miss a scrape → OK-ish           miss a scrape → wrong invoice
  Prometheus ✓                     use a real event / ledger system
```

Scrapes can miss a scrape interval; that’s OK for ops, not OK for invoices.

## Bottom line

Pull numbers, store time series, alert on PromQL. Reliability over perfect accounting.
