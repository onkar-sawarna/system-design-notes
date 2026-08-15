# 8. Best practices that make microservices integration easy

[Video](https://www.youtube.com/watch?v=Wby0d9Li5Hw) · Arpit Bhayani

## Remember this

> Services must talk to each other. Keep it easy with **CASH**:  
> **C**ompatible · **A**gnostic · **S**imple · **H**ide insides.  
> Don’t delete fields suddenly. Change in steps.

## What this is about

A microservice that nobody can call is a failed design. Integration is the **public contract**: HTTP/gRPC/events. This video is four rules (**CASH**) so other teams can keep shipping when you change your internals. Pairs with [shared DB vs DB per service](./03-sharing-databases-microservices.md) — leaking tables is the opposite of “hide insides.”

## Why this matters

A service alone does little. Real features (checkout, feed) need **stable interfaces** between teams.

## 4 rules — CASH

### 1. Compatible (old and new clients both work)

Be careful when you change:
- DB schema (if anyone else sees it — they shouldn’t)  
- API JSON  
- Queue message format  

**Do:** add fields; deprecate; remove in a later phase.  
**Don’t:** delete or change types overnight (mobile apps may be a week behind).

### 2. Agnostic (any stack can call you)

Your API must not force callers to use your language or framework. Keep the fancy tech **inside** the service.

### 3. Simple to use

If calling your API needs a 20-page wiki, the design failed — even if internals are brilliant.

Make it easy: obvious URLs/methods, boring JSON, common protocols (HTTP/gRPC), good errors.

### 4. Hide insides

Others should not know:
- Your private queues  
- Your private libraries  
- Your private DB  

Only a public API (REST / gRPC / documented events).

## Bottom line

Talk through a **stable public contract** — not through shared tables or internal topics.
