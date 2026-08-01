# 9. 10 Challenges adopting Microservices

[Video](https://www.youtube.com/watch?v=yTSq6hJFmUg) · Arpit Bhayani

## Remember this

> Microservices help — but they bring **10 hard problems**.  
> Short list: manage many services, watch them, find them, secure them, configure them, hard to go back, stop cascades, hard testing, plan for failure, messy dependencies.

## The 10 challenges (plain words)

| # | Challenge | What it means |
|---|-----------|----------------|
| 1 | Managing services | Too many tiny services, or one huge “macro” service |
| 2 | Monitoring & logs | Need metrics + **tracing** a request across services |
| 3 | Service discovery | At scale, how does A find B’s address? |
| 4 | Auth | Services must prove they’re allowed to call each other |
| 5 | Config | Passwords/keys can’t live in git; need one solid config system |
| 6 | No going back | After split + many languages/tools, monolith return is nearly impossible |
| 7 | Fault tolerance | One service failing shouldn’t kill everything |
| 8 | Testing | Spinning up *all* services for E2E tests is hard |
| 9 | Design for failure | Assume things break; add timeouts, retries, fallbacks |
| 10 | Dependencies | Sync call chains, shared libs, and shared data slow everyone down |

## Quick extras

**How to find services:** registry · load balancer · service mesh  

**3 dependency traps:**
1. Calling other services live (sync)  
2. Sharing common libraries  
3. Needing another team’s data  

## Bottom line

Don’t adopt microservices for the buzz. Budget for **ops, security, and people change** — not just splitting code.
