# Redis Pub/Sub

[Glossary](https://redis.io/glossary/pub-sub/) · Redis

## Remember this

> Publish to a **channel**. Broker fans out to **current** subscribers.  
> Producers and consumers **never talk directly** — they only know the channel name.  
> **Fire-and-forget:** nobody listening → message is **gone**. No replay. Need durability → **Streams**.

## What this is about

**Pub/Sub** (publish/subscribe) is a messaging style: senders put a message on a **named channel**; Redis copies it to everyone currently subscribed. It is how you broadcast “cache key X is stale” or “new chat line” without the publisher knowing how many listeners exist.

This is **not** a durable queue. If zero clients are subscribed, Redis accepts `PUBLISH` and **throws the message away**. Late joiners do not get history. For persistence and consumer groups, use **Redis Streams** (or Kafka/SQS).

## “Never talk directly”

The publisher does **not** know who will receive the message. The subscriber does **not** open a connection to a specific publisher. Both only know the channel name (`weather`, `cache:invalidate`).

```
Without pub/sub (HTTP):  Service A ──────► Service B   (must know B’s URL)
With pub/sub:            Publisher ──► channel ──► Subscriber(s)
```

Add a new subscriber; publisher code stays the same. The publisher does not wait for each consumer to finish (async fan-out).

```
App A:  PUBLISH weather "snow"
App B:  SUBSCRIBE weather   ← gets it
App C:  SUBSCRIBE weather   ← also gets it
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

Once a client `SUBSCRIBE`s, that **connection** is in subscriber mode (read-only). Use a **second connection** to publish.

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

## Use cases

Real-time chat, alerts, cache invalidation across app instances, microservice “something happened” fan-out.  
Not a job queue you can retry tomorrow.

## Bottom line

Redis Pub/Sub = live broadcast. Fast and decoupled. No history. Streams if you need a mailbox.
