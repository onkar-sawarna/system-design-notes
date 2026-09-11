# Redis Pub/Sub

[Glossary](https://redis.io/glossary/pub-sub/) · Redis

## Remember this

> Publish to a **channel**. Broker fans out to **current** subscribers.  
> Producers and consumers **never talk directly** — they only know the channel name.  
> **Fire-and-forget:** nobody listening → message is **gone**. No replay. Need durability → **Streams**.

## The story

Imagine a radio station called `weather`. The DJ (**publisher**) says “snow incoming” into the mic. Anyone with a radio tuned to that station (**subscriber**) hears it live. The DJ doesn’t know how many radios are on, and doesn’t wait for each listener to text “got it.”

If zero radios are on, the words leave the mic and vanish into the air. Late joiners don’t get a replay of yesterday’s broadcast. That’s Redis **Pub/Sub**: named **channel**, live fan-out, **fire-and-forget**.

Need “save the message until someone picks it up,” or replay history? That’s a different tool — Redis **Streams** (or Kafka/SQS), more like a voicemail inbox than live radio.

## What this is about

**Pub/Sub** (publish/subscribe) is a messaging style: senders put a message on a **named channel**; Redis copies it to everyone currently subscribed. It is how you broadcast “cache key X is stale” or “new chat line” without the publisher knowing how many listeners exist.

This is **not** a durable queue. If zero clients are subscribed, Redis accepts `PUBLISH` and **throws the message away**. Late joiners do not get history. For persistence and consumer groups, use **Redis Streams** (or Kafka/SQS).

## “Never talk directly”

The publisher does **not** know who will receive the message. The subscriber does **not** open a connection to a specific publisher. Both only know the channel name (`weather`, `cache:invalidate`).

```
Without pub/sub (HTTP):

  Service A ──────────────► Service B     (A must know B’s URL)

With pub/sub (live radio):

  Publisher ──► [ channel: weather ] ──► Subscriber B
                              │
                              └──────► Subscriber C
```

Add a new subscriber; publisher code stays the same. The publisher does not wait for each consumer to finish (async fan-out).

```
App A:  PUBLISH weather "snow"
App B:  SUBSCRIBE weather   ← gets it
App C:  SUBSCRIBE weather   ← also gets it

Nobody subscribed?
  PUBLISH returns 0  →  message forgotten (no mailbox)
```

If nobody is on `weather`, `PUBLISH` returns `0` — message forgotten.

## Commands

| Command | What |
|---------|------|
| `SUBSCRIBE channel…` | Listen on exact channel names |
| `PSUBSCRIBE pattern…` | Glob (`sports:*`) — `P` = **pattern** |
| `PUBLISH channel msg` | Broadcast; returns **number of receivers** |
| `UNSUBSCRIBE` / `PUNSUBSCRIBE` | Stop (exact vs pattern) |

`PSUBSCRIBE sports:*` gets `sports:hockey` and `sports:basketball`, not `weather:edmonton`.

```
Pattern subscribe:

  PSUBSCRIBE sports:*
       │
       ├── sports:hockey      ✓
       ├── sports:basketball  ✓
       └── weather:edmonton   ✗ (doesn't match)
```

Once a client `SUBSCRIBE`s, that **connection** is in subscriber mode (read-only). Use a **second connection** to publish.

```
One client, two connections:

  Conn 1: SUBSCRIBE weather     (listen only)
  Conn 2: PUBLISH / GET / SET   (do other work)
```

## Message shape

Exact subscribe: `message | channel | payload`  
Pattern subscribe: `pmessage | pattern | actual-channel | payload`  
(so you see both the glob that matched and the real channel)

## vs other messaging

| Style | Idea |
|--------|------|
| Point-to-point (HTTP/TCP) | Sender knows the exact receiver |
| Queue (RabbitMQ) | Messages sit in a buffer; usually **one** consumer wins each message |
| Redis Pub/Sub | Anonymous **live radio** — tuned in or you missed it |

```
  Queue:     msg sits until someone takes it (can retry later)
  Pub/Sub:   live broadcast — miss it and it's gone
  Streams:   durable log + consumer groups (mailbox you can replay)
```

## Use cases

Real-time chat, alerts, cache invalidation across app instances, microservice “something happened” fan-out.  
Not a job queue you can retry tomorrow.

## Bottom line

Redis Pub/Sub = live broadcast. Fast and decoupled. No history. Streams if you need a mailbox.
