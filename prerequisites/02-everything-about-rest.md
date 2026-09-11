# 2. Everything you need to know about REST

[Video](https://www.youtube.com/watch?v=uFGJVQvR59A) · Arpit Bhayani

## Remember this

> REST = **thing + action + response format**.  
> HTTP is just the common way to do it (`GET /students/1`).  
> We love it for **tools**. We hate it for **extra work + big JSON**.

## The story

Think of a library desk. You don’t shout “run query 47.” You name a *thing* (“book 12”), say what you want (“check it out”), and get it back in a familiar shape (a stamped slip — like JSON). REST is that desk style: resource + action + how the answer looks.

Almost everyone puts that desk on the public street of HTTP because every browser, cURL, and CDN already knows the road signs (`GET`, `POST`, status codes).

Inside the company warehouse, though, teams often switch to a tighter handoff (gRPC / binary): same idea of “ask for a thing,” but less chatty paperwork — because JSON is like writing every order on a fat sticky note when a short barcode would do.

## What this is about

**REST** (Representational State Transfer) is a **style** for client–server APIs — not a protocol, and not “any URL that uses HTTP.”

You expose **resources** (things) and **actions** on them, and you pick a **representation** (usually JSON). Almost everyone implements REST over **HTTP** because browsers, cURL, Postman, caches, and load balancers already speak it.

This note is the mental model plus why teams still move **internal** traffic to gRPC later.

## What REST is

```
  Resource (the thing)     Action              Representation
  ────────────────────     ──────              ──────────────
  student, order, book  +  get/create/…   →   JSON / XML / …
```

- **Thing (resource)** = student, order, book  
- **Action** = get / create / update / delete  
- **Response format** = JSON / XML / … (how bytes look on the wire; storage can be a different shape)

## Why REST + HTTP work well

| REST idea | In HTTP |
|-----------|---------|
| The thing | URL → `/students/1` |
| The action | Verb → `GET`, `POST`, `PUT`, `PATCH`, `DELETE` |

```
  Client                         Server
    │                              │
    │  GET /students/1             │
    │  Accept: application/json    │
    │ ─────────────────────────────►
    │                              │  look up student 1
    │  200 OK                      │  shape as JSON
    │  { "id": 1, "name": "Ada" }  │
    │ ◄─────────────────────────────
```

Example: `GET /students/1` = “give me student 1.”

**Why everyone uses it:** free tooling — cURL, Postman, CDNs/caches that understand `GET`, HTTPS, status codes.

## Problems (remember DVR)

```
  D — Duplicate work     every client encodes/decodes JSON + retries
  V — Verbose            JSON is fat vs binary
  R — Rigid              evolving fields/types is painful
```

1. **D**uplicate work — every client encodes/decodes JSON and retries  
2. **V**erbose — JSON is large vs binary  
3. **R**igid — evolving the contract (fields, types) is painful  

```
  Browser / mobile  ──REST/JSON──►  Public API
                                       │
                                       │  (inside the company)
                                       ▼
  Service A  ◄──── gRPC / binary ────►  Service B
```

So: **public / browser APIs** often stay REST. **Inside** the company, many teams use **RPC/gRPC** (smaller payloads, codegen, streaming).

## Bottom line

REST = resource + verb + representation. HTTP made it universal. Verbose JSON is why internals often aren’t REST.
