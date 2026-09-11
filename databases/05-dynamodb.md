# DynamoDB characteristics

[Docs](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html#ddb-characteristics) · AWS

## Remember this

> Serverless NoSQL. **Single-digit ms** at any scale.  
> **No JOINs** — denormalize; know access patterns up front.  
> Durable on ack (3 AZs). Pay per request; can scale to **zero**.

## The story

Imagine you open a food truck that suddenly goes viral on Prime Day. You don’t want to buy servers, patch them at 3am, or guess how many you’ll need next hour.

**DynamoDB** is AWS saying: “Give us a table shaped like your questions (‘get cart by userId’), and we’ll run the kitchen.” No JOIN buffet — you pre-plate the data so one lookup is enough (**denormalize** = store copies so you don’t combine tables at query time). When a write is acknowledged, copies already sit in three buildings (**AZs** = availability zones), so a single power outage doesn’t eat the order.

You pay for what you use; idle can mean nearly free. The trade: you must know your access patterns up front — ad-hoc “show me anything SQL” isn’t the product. Predictable millisecond replies at 100 or 100 million users is.

## What this is about

Amazon DynamoDB is a **fully managed NoSQL** database on AWS. You create a table; AWS runs the servers, replication, and failover. It is built for **operational** workloads (shopping carts, game state, sessions) where you need predictable **single-digit millisecond** latency whether you have 100 users or 100 million.

Unlike Postgres, you do not write arbitrary SQL joins. You design the table around **how you will query** (partition key, sort key, secondary indexes). In return you get almost no ops and huge scale. AWS launched it in 2012; it powers parts of Amazon.com / Prime Day–class traffic.

```
You manage:     table design + access patterns
AWS manages:    servers, disks, replicas, failover, patches

  App  ──API──►  DynamoDB (managed)
                    │
                    ├── AZ-a (copy)
                    ├── AZ-b (copy)
                    └── AZ-c (copy)   ← durable on ack
```

## Four traits

| Trait | Meaning |
|-------|---------|
| **Serverless** | No instances to patch. No version upgrades or maintenance windows. **On-demand** capacity: pay per request, scale to zero when idle, no cold start. **Provisioned** capacity exists if you want reserved throughput. |
| **NoSQL** | Key-value + document items. **No JOIN.** Denormalize so one query is enough. Still has **strong reads** and **ACID transactions** when you opt in. |
| **Fully managed** | Setup, HA, backups, encryption, monitoring. A new table is meant to be production-ready. |
| **Latency at scale** | Same ~ms target at 100 or 100M users. Features that don’t scale (JOINs) were left out on purpose. |

```
Design for known queries (not ad-hoc SQL):

  Item look-up shape:

  +------------------+------------------+
  | partition key    | sort key (opt.)  |  →  points at one item / range
  +------------------+------------------+
           │
           v
     "Get cart for user 42"
     "Orders for user 42 after date X"
```

## Extra capabilities (same intro page)

- **Global tables** — multi-active copies in several Regions (~99.999% SLA). Local reads/writes; no “promote a primary” failover dance.  
- **Transactions** — all-or-nothing across items / tables (`TransactWriteItems`).  
- **CDC** — DynamoDB Streams or Kinesis: every item change as an event (Lambda, etc.).  
- **LSI / GSI** — query by attributes that are not the primary key (see [local vs global indexes](./03-local-vs-global-indexes.md)).  
- **DAX** — managed cache in front; milliseconds → microseconds.  
- **PITR** — restore to any second in the last 35 days. Default: replicate across **3 Availability Zones** (99.99% SLA).

```
Hot path with DAX:

  App  →  DAX (µs cache)  →  DynamoDB (ms, durable)
```

## When to reach for it

Shopping cart, user sessions, game state, high-throughput OLTP with **known keys**.  
Ad-hoc “explore the data with SQL” → export / zero-ETL to Redshift or OpenSearch, don’t force DynamoDB to be a warehouse.

```
  Known key lookups / high QPS  →  DynamoDB
  Ad-hoc analytics / JOINs      →  warehouse (not DynamoDB)
```

## Bottom line

Trade query flexibility for ops-free, predictable latency. Access patterns must be known **before** you model the table.
