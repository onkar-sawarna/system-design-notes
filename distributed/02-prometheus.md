# Prometheus overview

[Docs](https://prometheus.io/docs/introduction/overview/) · Prometheus

## Remember this

> Prometheus = **pull** metrics over HTTP, store as **time series** (name + labels + timestamp).  
> One server is **autonomous** — no distributed DB required. That’s why you still trust it during an outage.  
> Great for “is the system sick?” **Not** for 100% accurate billing.

## What this is about

**Prometheus** is an open-source **monitoring and alerting** toolkit (born at SoundCloud, now a CNCF project like Kubernetes). Your apps expose numbers at `/metrics`. Prometheus **scrapes** (pulls) those endpoints on a timer and stores them as **time series**: how a number changed over time.

You graph it (often in Grafana) and fire alerts (“error rate > 5% for 5 minutes”). It is the system you still want **up during an outage**, so each Prometheus server stores data **locally** and does not depend on a shared database.

Same pull idea as health checks in [heartbeats](./01-heartbeats.md).

## What it stores

A **metric** is a number: request latency, open DB connections, QPS, CPU.

Each series looks like:

```
http_requests_total{status="500", path="/pay"}  @ timestamp → value
```

**Labels** (`status`, `path`) make the model multi-dimensional. **PromQL** is the query language (“rate of 500s on /pay over 5m”).

Example: site is slow. If `request_count` is huge, you scale out. If it isn’t, look at DB latency instead of blindly adding servers.

## How the pieces fit

```
Jobs / exporters  --(scrape HTTP)-->  Prometheus server  --> Grafana
Short-lived jobs  --> Pushgateway ↗         |
                                            +--> rules: record / alert
                                                      --> Alertmanager
```

| Piece | Role |
|-------|------|
| **Prometheus server** | Scrape + store on local disk + evaluate rules |
| **Client libraries** | Instrument your app (`/metrics`) |
| **Exporters** | Translate other systems into Prometheus format (Node Exporter for Linux, HAProxy, …) |
| **Pushgateway** | Batch jobs that die before the next scrape can push here |
| **Alertmanager** | Deduplicate, group, route pages (Slack, PagerDuty) |

Most components are Go static binaries — easy to run.

## Features that matter

- Default **pull** over HTTP (push only via gateway)  
- Targets from **service discovery** (Kubernetes) or a static list  
- **PromQL**, Grafana, built-in expression browser  
- Recording rules (precompute expensive queries) + alerting rules  

## When it fits / doesn’t

| Fits | Doesn’t |
|------|---------|
| Numeric time series, machines, microservices | Per-request **billing**, legal “every event perfectly” |
| Diagnose during outage (server stands alone) | Infinite retention / warehouse-scale analytics (use remote write + long-term store) |

Scrapes can miss a scrape interval; that’s OK for ops, not OK for invoices.

## Bottom line

Pull numbers, store time series, alert on PromQL. Reliability over perfect accounting.
