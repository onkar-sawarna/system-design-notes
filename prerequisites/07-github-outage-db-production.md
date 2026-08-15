# 7. GitHub Outage — How DBs are managed in production

[Video](https://www.youtube.com/watch?v=4mVJQJbw6Vw) · Arpit Bhayani

## Remember this

> App does **not** talk to MySQL directly.  
> Path: **App → ProxySQL → DB cluster**.  
> **Orchestrator** auto-promotes a replica if master dies.  
> **Anti-flapping** = wait before promoting again (stops total wipeout).  
> GitHub fixed it by **rolling back** ProxySQL + app change.

## What this is about

GitHub’s MySQL fleet is too big for “apps connect to the master IP.” They put a **proxy** in front and an **orchestrator** that promotes a replica if the master dies. This video walks an outage: a ProxySQL upgrade plus a master crash caused **repeated promotions** that knocked over the next master too. The lesson is production DB ops: proxy, auto-failover, **anti-flapping**, and the courage to **roll back**.

## What happened (story)

1. They upgraded **ProxySQL**  
2. Later, the **master** crashed  
3. The newly promoted master **also** crashed  
4. Even a **manual** promote crashed  
5. Fix: revert ProxySQL **and** the app change that required the new proxy  

Root shape: failover + extra load/config mismatch → death spiral.

## Two tools

### ProxySQL

A middle layer between apps and MySQL.

**Why:** pool connections, route reads/writes, hide topology, some query rules/caching.

```
Apps  →  ProxySQL  →  MySQL master / replicas
```

Apps don’t need to know who the current master is.

### Orchestrator

Watches the MySQL cluster. Master dies → automatically make a replica the new master (seconds, not a human at 3am).

## Anti-flapping (very important)

Without a cool-off: master dies → promote replica → that box dies under the same load → promote again → **you fail over until the cluster is empty**.

**Anti-flapping:** after one promote, **wait** before the next. You may stay down a bit longer, but you don’t burn every replica.

## Bottom line

Production DBs need **proxy + auto-failover + anti-flap + rollback practice**. Replicas alone are not an HA story.
