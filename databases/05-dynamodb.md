# DynamoDB characteristics

[Docs](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html#ddb-characteristics) · AWS

## Remember this

> Serverless NoSQL. **Single-digit ms** at any scale.  
> **No JOINs** — denormalize; know access patterns up front.  
> Durable on ack (3 AZs). Pay per request; can scale to **zero**.

## What this is about

Amazon DynamoDB is a **fully managed NoSQL** database on AWS. You create a table; AWS runs the servers, replication, and failover. It is built for **operational** workloads (shopping carts, game state, sessions) where you need predictable **single-digit millisecond** latency whether you have 100 users or 100 million.

Unlike Postgres, you do not write arbitrary SQL joins. You design the table around **how you will query** (partition key, sort key, secondary indexes). In return you get almost no ops and huge scale. AWS launched it in 2012; it powers parts of Amazon.com / Prime Day–class traffic.

## Four traits

| Trait | Meaning |
|-------|---------|
| **Serverless** | No instances to patch. No version upgrades or maintenance windows. **On-demand** capacity: pay per request, scale to zero when idle, no cold start. **Provisioned** capacity exists if you want reserved throughput. |
| **NoSQL** | Key-value + document items. **No JOIN.** Denormalize so one query is enough. Still has **strong reads** and **ACID transactions** when you opt in. |
| **Fully managed** | Setup, HA, backups, encryption, monitoring. A new table is meant to be production-ready. |
| **Latency at scale** | Same ~ms target at 100 or 100M users. Features that don’t scale (JOINs) were left out on purpose. |

## Extra capabilities (same intro page)

- **Global tables** — multi-active copies in several Regions (~99.999% SLA). Local reads/writes; no “promote a primary” failover dance.  
- **Transactions** — all-or-nothing across items / tables (`TransactWriteItems`).  
- **CDC** — DynamoDB Streams or Kinesis: every item change as an event (Lambda, etc.).  
- **LSI / GSI** — query by attributes that are not the primary key (see [local vs global indexes](./03-local-vs-global-indexes.md)).  
- **DAX** — managed cache in front; milliseconds → microseconds.  
- **PITR** — restore to any second in the last 35 days. Default: replicate across **3 Availability Zones** (99.99% SLA).

## When to reach for it

Shopping cart, user sessions, game state, high-throughput OLTP with **known keys**.  
Ad-hoc “explore the data with SQL” → export / zero-ETL to Redshift or OpenSearch, don’t force DynamoDB to be a warehouse.

## Bottom line

Trade query flexibility for ops-free, predictable latency. Access patterns must be known **before** you model the table.
