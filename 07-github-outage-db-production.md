# 7. GitHub Outage — How DBs are managed in production

[Video](https://www.youtube.com/watch?v=4mVJQJbw6Vw) · Arpit Bhayani

## Remember this

> App does **not** talk to MySQL directly.  
> Path: **App → ProxySQL → DB cluster**.  
> **Orchestrator** auto-promotes a replica if master dies.  
> **Anti-flapping** = wait before promoting again (stops total wipeout).  
> GitHub fixed it by **rolling back** ProxySQL + app change.

## What happened

1. They upgraded ProxySQL  
2. Later, master DB crashed  
3. New master also crashed  
4. Manual promote also crashed  
5. Fix: revert ProxySQL **and** the app change that needed it  

## Two tools

### ProxySQL

A middle layer between apps and MySQL.

**Why:** manage connections, route queries, security, some caching.

```
Apps  →  ProxySQL  →  MySQL master / replicas
```

### Orchestrator

Watches the MySQL cluster.  
Master dies → automatically make a replica the new master (in seconds).

## Anti-flapping (very important)

Without it: master dies → promote → that one dies under load → promote again → **all nodes die**.

**Cool-off:** after one promote, wait before the next.  
You may be down for a bit, but you don’t burn the whole cluster.

## Bottom line

Production DBs need: **proxy + auto-failover + careful rollbacks**.  
Replicas alone are not enough.
