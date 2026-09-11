# Heartbeats in Distributed Systems

[Blog](https://arpitbhayani.me/blogs/heartbeats-in-distributed-systems) · Arpit Bhayani

## Remember this

> Heartbeat = tiny periodic **“I’m alive”**.  
> Stop arriving within a **timeout** → treat the node as dead (drop from LB, failover).  
> Design fight: **detect fast** vs **don’t cry wolf** (GC pause, congestion ≠ crash).

## The story

Imagine a night security desk watching dozens of buildings across a city.
Every few minutes each watchman radios in: “Building 7 — still here.”
As long as those check-ins keep arriving, the desk assumes everything is fine.

If Building 12 goes silent past the agreed timeout, the desk acts —
pull it off the “open for visitors” list, send a backup crew, stop routing people there.
That silence *usually* means a crash. Sometimes it doesn’t: the watchman is stuck in a slow elevator,
or the radio channel is jammed. Declare them dead too fast and you cry wolf; wait too long and
real visitors keep walking into a dark building.

So the whole design fight is two knobs: how often to ping (“I’m alive”), and how long silence
counts as death. Push means the watchman calls in; pull means the desk phones them. Huge cities
can’t rely on one central desk — neighbors gossip “I heard 12 is quiet” until the rumor spreads.
And if the city is cut in half by a flooded bridge, each half may think *it* is the only survivor
and start making decisions alone — that’s split-brain, and you fix it with majority rules.

## What this is about

In one process you know if a thread died. Across **many machines**, you cannot. A node might crash, hang in garbage collection, or sit behind a broken network.

Everyday picture: a night watchman who radios “still here” every few minutes. If the radio goes quiet too long, you assume something’s wrong — even though they might just be stuck in a slow elevator (false alarm).

**Heartbeats** are that radio check: send a tiny “I’m alive” on a timer. If the monitor doesn’t hear it soon enough, it **assumes failure** and acts (remove from the load balancer, elect a new leader, stop sending traffic).

The hard part is not sending the ping — it is choosing **interval** and **timeout** so you detect real death quickly without declaring a slow-but-alive node dead.

```
  Node A                Monitor / peers
    │                        │
    │── "I'm alive" ────────►│  t=0
    │── "I'm alive" ────────►│  t=5s
    │── "I'm alive" ────────►│  t=10s
    │        …silence…       │
    │                        │  t > timeout
    │                        ▼
                    mark FAILED → drop / failover
```

## The contract

Sender: every N seconds, send `{node_id, timestamp, sequence}`.  
Receiver: remember last-seen time. If `now - last_seen > timeout` → failed.

```
  last_seen ──────────── timeout ──────────── now
       │                    │                  │
       └──── still OK ──────┘                  │
                            └──── DEAD? ───────┘
```

Typical knobs:
- Interval: ~**1–10 seconds**  
- Timeout: **2–3× interval**, or **≥10× round-trip time**  
- Often require **several missed beats** so one dropped packet isn’t a funeral  

Too frequent → extra bandwidth (1000 nodes × 2 msgs/s adds up) + extra false alarms (GC, congestion).  
Too slow → users still hit a dead box for 30+ seconds.

## Push vs pull

```
  PUSH ("I am alive")              PULL ("Are you alive?")
  ───────────────────              ───────────────────────
  Node ──beat──► Monitor           Monitor ──PING──► Node
                                      │◄──PONG──│

  Examples: kubelet, YARN,         Examples: LB health checks,
            Celery workers                   Prometheus scrape,
                                             Redis Sentinel
```

| | Push (“I am alive”) | Pull (“Are you alive?”) |
|--|---------------------|-------------------------|
| Who starts | The node | The monitor |
| Examples | Kubernetes kubelet, Hadoop YARN, Celery workers | Load-balancer health checks, Prometheus scrape, Redis Sentinel `PING` |

**Push** fails if the node is so dead it cannot send. Firewalls may also block outbound.  
**Pull** puts load on the monitor (must poll everyone) but works with inbound-only nodes.  
Many systems do **both**.

## Smarter than a fixed timeout: phi accrual

Cassandra’s **phi accrual** detector does not flip a boolean. It computes a **suspicion score** from how late heartbeats have been historically — more like “how weird is this silence?” than “one late packet = dead.”

```
  on-time beats → phi stays low
  a bit late    → phi creeps up
  very late     → phi high → declare dead

  Phi 1 ≈ 90% likely dead
  Phi 2 ≈ 99%
  Phi 3 ≈ 99.9%
```

Jitter raises phi slowly instead of “one late packet = dead.”

## Huge clusters: gossip

One central monitor for 10k nodes is a bottleneck and a single point of failure. **Gossip:** each node randomly exchanges membership + heartbeat counters with a few peers. Failure news spreads like a rumor in a crowd.

```
  ❌ one monitor for everyone          ✓ gossip (rumors)
  ───────────────────────────          ─────────────────
         Monitor                       A ←→ B
        /  |  \                        ↕     ↕
       A   B   C … 10k                 C ←→ D   (random peers)
         SPOF + hot spot               no SPOF; eventual view
```

Win: no SPOF, message count per node stays roughly constant.  
Cost: **eventual** view of membership — two nodes can briefly disagree who is dead.

## Partitions / split-brain

If the network **splits**, each side stops hearing the other and may both think “we are the surviving cluster” and accept writes → **split-brain** (diverging data).

```
  BEFORE                         AFTER PARTITION
  ──────                         ───────────────
  [ A B C D E ]                  [ A B C ]  |  [ D E ]
     one cluster                  "we're up!" | "we're up!"
                                  both write → data forks 💥

  Fix: QUORUM — only a majority may lead / take writes.
       Minority steps down.
```

## Real systems

- **Kubernetes:** kubelet reports every **10s**; **40s** silent → node `NotReady`. **Liveness** probe = restart container; **readiness** = take off the Service.  
- **Cassandra:** gossip + phi threshold ~8.  
- **etcd / Raft:** leader heartbeats ~**100ms**; miss the election timeout → new election.

## Bottom line

Heartbeats answer “is this box still here?” Interval, timeout, and algorithm decide whether you fail fast or fail **wrong**.
