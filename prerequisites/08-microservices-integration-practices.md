# 8. Best practices that make microservices integration easy

[Video](https://www.youtube.com/watch?v=Wby0d9Li5Hw) · Arpit Bhayani

## Remember this

> Services must talk to each other. Keep it easy with **CASH**:  
> **C**ompatible · **A**gnostic · **S**imple · **H**ide insides.  
> Don’t delete fields suddenly. Change in steps.

## The story

Imagine every team in a company speaks through a shared front door: a posted menu of what you can order (the public API). CASH is how you keep that door usable — Compatible, Agnostic, Simple, Hide insides.

Compatible means you don’t yank “soup of the day” off the menu overnight while mobile apps still order it; you add dishes, mark old ones deprecated, remove later. Agnostic means callers can be Go, Java, or a phone — they shouldn’t need your weird kitchen gadgets. Simple means one glance at the menu is enough; Hide insides means the walk-in freezer and private recipes stay private.

Break that contract and checkout dies even if your service’s code is beautiful.

## What this is about

A microservice that nobody can call is a failed design. Integration is the **public contract**: HTTP/gRPC/events.

This video is four rules (**CASH**) so other teams can keep shipping when you change your internals. Pairs with [shared DB vs DB per service](./03-sharing-databases-microservices.md) — leaking tables is the opposite of “hide insides.”

## Why this matters

A service alone does little. Real features (checkout, feed) need **stable interfaces** between teams.

```
  Checkout needs:
     Orders ──API──► Inventory
        │                │
        └──API──► Payments

  If any contract breaks overnight → checkout dies
```

## 4 rules — CASH

```
  C  Compatible   old + new clients both work
  A  Agnostic     any language/stack can call you
  S  Simple       no 20-page wiki to make one call
  H  Hide insides only a public API / events
```

### 1. Compatible (old and new clients both work)

Be careful when you change:
- DB schema (if anyone else sees it — they shouldn’t)  
- API JSON  
- Queue message format  

```
  Safe evolution:

  v1: { "name": "Ada" }
  v2: { "name": "Ada", "email": "a@x.com" }   ← add field (old clients ignore it)
  later: stop writing "name", then remove it     ← deprecate in steps

  Unsafe: delete "name" overnight → mobile apps crash
```

**Do:** add fields; deprecate; remove in a later phase.  
**Don’t:** delete or change types overnight (mobile apps may be a week behind).

### 2. Agnostic (any stack can call you)

Your API must not force callers to use your language or framework. Keep the fancy tech **inside** the service.

```
  Callers:  Go · Java · Python · mobile
                │
                ▼  plain HTTP / gRPC
           Your service
           (Rust, weird ORM — nobody cares)
```

### 3. Simple to use

If calling your API needs a 20-page wiki, the design failed — even if internals are brilliant.

Make it easy: obvious URLs/methods, boring JSON, common protocols (HTTP/gRPC), good errors.

### 4. Hide insides

Others should not know:
- Your private queues  
- Your private libraries  
- Your private DB  

```
  Public:     POST /orders     (document this)
  Private:    internal Kafka topic, table names, helpers
              ▲ don't expose these
```

Only a public API (REST / gRPC / documented events).

## Bottom line

Talk through a **stable public contract** — not through shared tables or internal topics.
