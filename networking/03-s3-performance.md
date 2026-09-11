# Optimize AWS S3 performance

[Article](https://aws.plainenglish.io/optimize-your-aws-s3-performance-27b057f231a3) · AWS in Plain English (Sakshi Khandelwal)

## Remember this

> S3 already scales: **~3,500 writes** and **~5,500 reads**/sec **per prefix**; latency often **100–200 ms**.  
> Go faster with: **multipart upload**, **Transfer Acceleration** (via edge), **byte-range GETs**, **S3 Select** (filter on server).  
> Prefix = folder-like path (`bucket/folder1/sub1/` → prefix `folder1/sub1`). More prefixes → more parallel throughput.

## The story

S3 is already a huge, auto-scaling warehouse. Each “folder path” (prefix) is roughly one lane
of traffic — thousands of reads and writes per second per lane. Need more total throughput?
Spread keys across more prefixes so you open more lanes.

When a single crate is enormous, don’t shove it through one door: **multipart upload**
splits it into boxes that travel in parallel, then S3 staples them together. Fail one box?
Retry that box, not the whole 2 GB.

If you’re in Sydney and the bucket lives in Virginia, **Transfer Acceleration** sends you
to a nearby loading dock first; the long haul rides Amazon’s private highway instead of
the crowded public internet. For downloads, ask for **byte ranges** in parallel — or only
the first page if that’s all you need. And if you only care about a few rows in a giant CSV,
**S3 Select** lets the warehouse filter before shipping so your laptop isn’t drowning in bytes.

Same “edge” flavor as a CDN, but here the goal is faster path *into/out of* S3, not forever
serving a cached website.

## What this is about

**S3** is object storage (files as objects in buckets). Out of the box it’s already high-scale. This article is about **making transfers and reads faster** when you have big files, distant clients, or “I only need part of the object.”

Everyday picture: S3 is a huge warehouse. You go faster by (1) shipping a big crate in **parallel boxes**, (2) driving to a **nearby loading dock** that then uses Amazon’s private highway, (3) asking for **only the pages you need**, or (4) letting the warehouse **filter the spreadsheet** before shipping.

Related: [CDN](./02-what-is-a-cdn.md) (edge caches copies); Transfer Acceleration also uses **edge**, but to **speed the path into/out of S3**, not to replace origin forever.

## Baseline performance

| Fact | Meaning (plain) |
|------|-----------------|
| Auto scale | Handles high request rates without you sharding buckets by hand |
| Latency | Often ~100–200 ms |
| Per-prefix limits (article) | ≥ **3,500** PUT/COPY/POST/DELETE and ≥ **5,500** GET/HEAD per second **per prefix** |
| Prefixes | Unlimited count — spread keys across many prefixes to raise total QPS |

Example: object `s3://bucket/folder1/sub1/file` → prefix roughly `folder1/sub1`.

```
  One prefix = one "lane" of throughput

  bucket/logs/2026/…     ──► ~3.5k writes/s, ~5.5k reads/s
  bucket/images/a/…      ──► another full lane
  bucket/images/b/…      ──► another full lane

  More prefixes → more parallel lanes
```

## 1. Multipart upload

Split a large object into parts → upload parts **in parallel** → S3 assembles them.

```
  BIG FILE (e.g. 2 GB)
       │
       ▼ split
  ┌────┐ ┌────┐ ┌────┐ ┌────┐
  │ P1 │ │ P2 │ │ P3 │ │ P4 │  upload in parallel
  └──┬─┘ └──┬─┘ └──┬─┘ └──┬─┘
     └──────┴───┬──┴──────┘
                ▼
         S3 assembles → one object

  Fail? Retry one part, not the whole 2 GB.
```

| Rule of thumb | |
| ------------- | ---------------------------------------------------------------------------------------- |
| **> 5 GB** | Multipart is **required** |
| **> ~100 MB** | **Recommended** (faster + better on flaky networks — retry one part, not the whole file) |

## 2. S3 Transfer Acceleration

Speeds **upload and download** for clients far from the bucket’s region.

```
  WITHOUT acceleration
  ────────────────────
  Client (Sydney) ════ slow public internet ════► S3 (Virginia)

  WITH Transfer Acceleration
  ──────────────────────────
  Client (Sydney)
       │  short public hop
       ▼
  Nearest AWS Edge (Sydney)
       │  AWS private backbone (fast)
       ▼
  S3 bucket (Virginia)
```

Public path is short (to nearby edge); the long haul uses AWS’s backbone. Works with multipart. Enable under bucket **Properties → Transfer Acceleration** (extra cost — check pricing).

Same *edge* idea as a CDN, but the goal is **accelerated transfer to S3**, not “serve a cached public website.”

## 3. Byte-range fetches

Ask for **only some bytes** of an object (`Range` header) — and you can fire **many parallel GETs** for different ranges of a big file.

```
  Object: [========== 1 GB ==========]

  GET bytes 0–256MB     ──┐
  GET bytes 256–512MB   ──┼── parallel → stitch locally
  GET bytes 512–768MB   ──┤
  GET bytes 768–1024MB  ──┘

  Or: GET first 1KB only (just the header)
```

| Use | Why |
| ----------------- | ---------------------------------------------------------------- |
| Parallel download | Faster download of large objects; one failed range retries alone |
| Partial read | e.g. only the header (first N bytes) |

## 4. S3 Select

Run a **SQL-like filter on the object inside S3**. S3 returns only matching rows/columns → less network, less CPU on your client.

```
  WITHOUT Select                    WITH S3 Select
  ──────────────                    ──────────────
  Download whole CSV (2 GB)         "SELECT id, amount
  filter on your laptop               WHERE country='IN'"
                                    S3 returns tiny result
```

Caveats (from discussion of the article): typically **CSV / JSON / Parquet** on a **single** object — not “query the whole bucket like a database.”

## Quick pick

| Problem | Reach for |
| ----------------------------------------- | ------------------------------------ |
| Big file upload | Multipart (± Transfer Acceleration) |
| Client far from bucket region | Transfer Acceleration |
| Huge download / resume-friendly | Byte-range GETs |
| Need a few rows from a big CSV/JSON/Parquet | S3 Select |
| Hitting request rate limits | Spread keys across more **prefixes** |

```
  Need speed?
       │
       ├─ big upload ──────────► multipart (+ TA if far)
       ├─ far from region ─────► Transfer Acceleration
       ├─ big download ────────► parallel byte-ranges
       ├─ filter huge object ──► S3 Select
       └─ hitting QPS limits ──► more prefixes
```

## Bottom line

S3 is already fast per prefix. For more speed: **parallelize** (multipart, ranges), **shorten the public path** (Transfer Acceleration), and **fetch less** (ranges, Select).
