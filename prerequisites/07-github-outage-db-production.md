# 7. GitHub Outage — How DBs are managed in production

[Video](https://www.youtube.com/watch?v=4mVJQJbw6Vw) · Arpit Bhayani

## Remember this

> App does **not** talk to MySQL directly.  
> Path: **App → ProxySQL → DB cluster**.  
> **Orchestrator** auto-promotes a replica if master dies.  
> **Anti-flapping** = wait before promoting again (stops total wipeout).  
> GitHub fixed it by **rolling back** ProxySQL + app change.

## The story

Think of a busy hotel with one front desk number. Guests never dial individual rooms; they call the concierge (ProxySQL), who routes them to whoever is on duty as manager (the MySQL master). If the manager collapses, an orchestrator (the auto-promoter) pins a badge on a deputy within seconds.

GitHub’s outage was a bad night at that hotel: they upgraded the concierge, the manager fell, a deputy got the badge — then *that* deputy fell under the same load, and promotions kept cascading until rooms emptied. Anti-flapping is the cool-off: after one promotion, wait and fix the load before you burn every deputy.

They stopped the spiral by rolling back the concierge upgrade and the app change that depended on it — courage to undo beats inventing a hero fix at 3am.

## What this is about

GitHub’s MySQL fleet is too big for “apps connect to the master IP.” They put a **proxy** in front and an **orchestrator** that promotes a replica if the master dies.

This video walks an outage: a ProxySQL upgrade plus a master crash caused **repeated promotions** that knocked over the next master too. The lesson is production DB ops: proxy, auto-failover, **anti-flapping**, and the courage to **roll back**.

## What happened (story)

```
  1. Upgrade ProxySQL
  2. Master crashes
  3. Orchestrator promotes replica → new master
  4. New master also crashes (same bad load / config)
  5. Promote again… cluster starts emptying
  6. Fix: roll back ProxySQL + the app change that needed it
```

Root shape: failover + extra load/config mismatch → death spiral.

## Two tools

### ProxySQL

A middle layer between apps and MySQL.

**Why:** pool connections, route reads/writes, hide topology, some query rules/caching.

```
  ┌──────┐   ┌──────┐   ┌──────┐
  │ App  │   │ App  │   │ App  │
  └──┬───┘   └──┬───┘   └──┬───┘
     │          │          │
     └──────────┼──────────┘
                ▼
           ┌─────────┐
           │ ProxySQL│   ← apps only know this address
           └────┬────┘
        ┌───────┼───────┐
        ▼       ▼       ▼
     Master  Replica  Replica
```

Apps don’t need to know who the current master is.

### Orchestrator

Watches the MySQL cluster. Master dies → automatically make a replica the new master (seconds, not a human at 3am).

```
  Before:   [Master*] [Replica] [Replica]
                      ▲
  Master dies ────────┘

  After:    [dead]    [Master*] [Replica]
             Orchestrator flipped the pointer
```

## Anti-flapping (very important)

Without a cool-off: master dies → promote replica → that box dies under the same load → promote again → **you fail over until the cluster is empty**.

```
  WITHOUT anti-flap:                 WITH anti-flap:

  M dies → promote R1                M dies → promote R1
  R1 dies → promote R2               wait (cool-off)
  R2 dies → promote R3               investigate / fix load
  … cluster empty                    then promote again if needed
```

**Anti-flapping:** after one promote, **wait** before the next. You may stay down a bit longer, but you don’t burn every replica.

## Bottom line

Production DBs need **proxy + auto-failover + anti-flap + rollback practice**. Replicas alone are not an HA story.
