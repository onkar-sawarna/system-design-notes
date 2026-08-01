# 1. How to approach System Design?

[Video](https://www.youtube.com/watch?v=1r9bPisYaOQ) · Arpit Bhayani

## Remember this

> Start from the **business need**.  
> Know the core? → **Spiral**. Unsure? → **MVP** (fix what breaks next).  
> Always: **Fence**, **Ask**, **Challenge** (FAC).

## What is system design?

Turn a customer/business problem into a real system (app, service, library, even hardware).

**3 layers** (in an interview, pick one and go deep):
1. Big picture — services and how they talk  
2. Logic — algorithms and data  
3. Hardware — machines, capacity, backups  

## Two ways to design

| | Spiral | MVP |
|---|--------|-----|
| Start | One strong core (DB / queue / …) | Tiny Day-0 (1 API + 1 DB) |
| Grow | Add rings around it | Fix the next bottleneck |
| When | You know this problem | You don’t know the scale path yet |

**Spiral example:** payments DB → payment services → retries  
**MVP example:** 1 box → add LB → add replicas → add queue → split later  

## Always do FAC

1. **Fence** — don’t design forever; set what is out of scope  
2. **Ask** — scale, speed, must-haves  
3. **Challenge** — why this DB? why sync? why this protocol?  

## Interview steps

1. Say the problem in your words  
2. Fence + ask questions  
3. Draw simple design, then grow it  
4. Say tradeoffs out loud  

**Don’t:** jump to Kafka/Redis with no reason.
