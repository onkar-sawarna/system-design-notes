# Optimize AWS S3 performance

[Article](https://aws.plainenglish.io/optimize-your-aws-s3-performance-27b057f231a3) · AWS in Plain English (Sakshi Khandelwal)

## Remember this

> S3 already scales: **~3,500 writes** and **~5,500 reads**/sec **per prefix**; latency often **100–200 ms**.  
> Go faster with: **multipart upload**, **Transfer Acceleration** (via edge), **byte-range GETs**, **S3 Select** (filter on server).  
> Prefix = folder-like path (`bucket/folder1/sub1/` → prefix `folder1/sub1`). More prefixes → more parallel throughput.

## What this is about

**S3** is object storage (files as objects in buckets). Out of the box it’s already high-scale. This article is about **making transfers and reads faster** when you have big files, distant clients, or “I only need part of the object.”

Related: [CDN](../networking/02-what-is-a-cdn.md) (edge caches copies); Transfer Acceleration also uses **edge**, but to **speed the path into/out of S3**, not to replace origin forever.

## Baseline performance


| Fact                        | Meaning                                                                             |
| --------------------------- | ----------------------------------------------------------------------------------- |
| Auto scale                  | Handles high request rates without you sharding buckets by hand                     |
| Latency                     | Often ~100–200 ms                                                                   |
| Per-prefix limits (article) | ≥ **3,500** PUT/COPY/POST/DELETE and ≥ **5,500** GET/HEAD per second **per prefix** |
| Prefixes                    | Unlimited count — spread keys across many prefixes to raise total QPS               |


Example: object `s3://bucket/folder1/sub1/file` → prefix roughly `folder1/sub1`.

## 1. Multipart upload

Split a large object into parts → upload parts **in parallel** → S3 assembles them.


| Rule of thumb |                                                                                          |
| ------------- | ---------------------------------------------------------------------------------------- |
| **> 5 GB**    | Multipart is **required**                                                                |
| **> ~100 MB** | **Recommended** (faster + better on flaky networks — retry one part, not the whole file) |




## 2. S3 Transfer Acceleration

Speeds **upload and download** for clients far from the bucket’s region.

```
Client ──(public internet)──► nearest AWS Edge
                                    │
                                    └──(AWS private network)──► S3 bucket
```

Public path is short (to nearby edge); the long haul uses AWS’s backbone. Works with multipart. Enable under bucket **Properties → Transfer Acceleration** (extra cost — check pricing).

Same *edge* idea as a CDN, but the goal is **accelerated transfer to S3**, not “serve a cached public website.”

## 3. Byte-range fetches

Ask for **only some bytes** of an object (`Range` header) — and you can fire **many parallel GETs** for different ranges of a big file.


| Use               | Why                                                              |
| ----------------- | ---------------------------------------------------------------- |
| Parallel download | Faster download of large objects; one failed range retries alone |
| Partial read      | e.g. only the header (first N bytes)                             |




## 4. S3 Select

Run a **SQL-like filter on the object inside S3**. S3 returns only matching rows/columns → less network, less CPU on your client.

Caveats (from discussion of the article): typically **CSV / JSON / Parquet** on a **single** object — not “query the whole bucket like a database.”

## Quick pick


| Problem                                     | Reach for                            |
| ------------------------------------------- | ------------------------------------ |
| Big file upload                             | Multipart (± Transfer Acceleration)  |
| Client far from bucket region               | Transfer Acceleration                |
| Huge download / resume-friendly             | Byte-range GETs                      |
| Need a few rows from a big CSV/JSON/Parquet | S3 Select                            |
| Hitting request rate limits                 | Spread keys across more **prefixes** |




## Bottom line

S3 is already fast per prefix. For more speed: **parallelize** (multipart, ranges), **shorten the public path** (Transfer Acceleration), and **fetch less** (ranges, Select).