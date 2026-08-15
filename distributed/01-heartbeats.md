# Heartbeats in Distributed Systems

[Blog](https://arpitbhayani.me/blogs/heartbeats-in-distributed-systems) · Arpit Bhayani

## Remember this

> Heartbeat = tiny periodic **“I’m alive”**.  
> Stop arriving within a **timeout** → treat the node as dead (drop from LB, failover).  
> Design fight: **detect fast** vs **don’t cry wolf** (GC pause, congestion ≠ crash).

## What this is about

In one process you know if a thread died. Across **many machines**, you cannot. A node might crash, hang in garbage collection, or sit behind a broken network. **Heartbeats** are the standard trick: send a tiny “I’m alive” on a timer. If the monitor doesn’t hear it soon enough, it **assumes failure** and acts (remove from the load balancer, elect a new leader, stop sending traffic).

The hard part is not sending the ping — it is choosing **interval** and **timeout** so you detect real death quickly without declaring a slow-but-alive node dead.

## The contract

Sender: every N seconds, send `{node_id, timestamp, sequence}`.  
Receiver: remember last-seen time. If `now - last_seen > timeout` → failed.

Typical knobs:
- Interval: ~**1–10 seconds**  
- Timeout: **2–3× interval**, or **≥10× round-trip time**  
- Often require **several missed beats** so one dropped packet isn’t a funeral  

Too frequent → extra bandwidth (1000 nodes × 2 msgs/s adds up) + extra false alarms (GC, congestion).  
Too slow → users still hit a dead box for 30+ seconds.

## Push vs pull

| | Push (“I am alive”) | Pull (“Are you alive?”) |
|--|---------------------|-------------------------|
| Who starts | The node | The monitor |
| Examples | Kubernetes kubelet, Hadoop YARN, Celery workers | Load-balancer health checks, Prometheus scrape, Redis Sentinel `PING` |

**Push** fails if the node is so dead it cannot send. Firewalls may also block outbound.  
**Pull** puts load on the monitor (must poll everyone) but works with inbound-only nodes.  
Many systems do **both**.

## Smarter than a fixed timeout: phi accrual

Cassandra’s **phi accrual** detector does not flip a boolean. It computes a **suspicion score** from how late heartbeats have been historically.

- Phi 1 ≈ 90% likely dead  
- Phi 2 ≈ 99%  
- Phi 3 ≈ 99.9%  

Jitter raises phi slowly instead of “one late packet = dead.”

## Huge clusters: gossip

One central monitor for 10k nodes is a bottleneck and a single point of failure. **Gossip:** each node randomly exchanges membership + heartbeat counters with a few peers. Failure news spreads like a rumor.

Win: no SPOF, message count per node stays roughly constant.  
Cost: **eventual** view of membership — two nodes can briefly disagree who is dead.

## Partitions / split-brain

If the network **splits**, each side stops hearing the other and may both think “we are the surviving cluster” and accept writes → **split-brain** (diverging data).

**Quorum:** only a majority may elect a leader or take writes. The minority partition steps down.

## Real systems

- **Kubernetes:** kubelet reports every **10s**; **40s** silent → node `NotReady`. **Liveness** probe = restart container; **readiness** = take off the Service.  
- **Cassandra:** gossip + phi threshold ~8.  
- **etcd / Raft:** leader heartbeats ~**100ms**; miss the election timeout → new election.

## Bottom line

Heartbeats answer “is this box still here?” Interval, timeout, and algorithm decide whether you fail fast or fail **wrong**.
