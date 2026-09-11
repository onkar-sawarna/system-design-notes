# Consistent Hashing

[Blog](https://arpitbhayani.me/blogs/consistent-hashing) · Arpit Bhayani  
Famous for: Dynamo paper, BitTorrent, Akamai caches, Cassandra / Redis Cluster–style rings.

## Remember this

> Naive `hash(key) % N` **reshuffles almost everything** when N changes.  
> Consistent hashing: put keys **and** nodes on a big fixed ring; key → **next node clockwise**.  
> Scale up/down moves only ~**k/n** keys (k = keys, n = nodes) — not the whole dataset.

## The story

You’re running a delivery city with warehouses and packages.
The lazy rule is: number the warehouses 0…N−1, hash the package address, take modulo N,
and send it there. It works — until you open a new warehouse. N changes, the modulo changes,
and suddenly almost every package “belongs” somewhere else. The whole city has to reshuffle boxes.
That’s what `hash(key) % N` does when you add a node.

Consistent hashing is a roundabout instead. Paint a huge fixed circle of address slots
(independent of how many warehouses you have). Place each warehouse at a point on that circle.
A package’s hash also lands on the circle — you deliver to the **next warehouse clockwise**.

Open a new warehouse between two others and only the short arc of packages that used to pass
that spot change owners. Close one and only *its* packages move to the next neighbor clockwise.
Everyone else stays put. Same idea for caches, shards, and peer-to-peer rings:
scale without rewriting the whole map of the city.

## What this is about

You have a **distributed store** (files, cache objects, shards). You need a rule: *which node owns this key?*

Everyday picture: a roundabout (traffic circle). Each warehouse sits at a spot on the circle. A package’s address also lands somewhere on the circle — you deliver it to the **next warehouse clockwise**. Add a new warehouse and only packages on that short arc change owners — not every package in the city.

The obvious rule is `hash(key) % number_of_nodes`. It works until you add or remove a node — then `N` changes, the modulo changes, and **most keys map to a different node**. You must migrate almost everything. That is too expensive for live systems.

**Consistent hashing** keeps the hash space **huge and fixed** (e.g. `0 … 2^128−1`). Nodes and keys both land as points on that “ring.” A key belongs to the **first node clockwise** (to the “right”) of its hash. Adding a node only steals keys from its clockwise neighbor. Related: [sharding](../prerequisites/15-sharding-partitioning.md).

## The naive problem (`mod N`)

Example: 5 storage nodes, `hash = sum(bytes) % 5`.

```
upload(path) → index = hash(path) % 5 → storage_nodes[index]
```

```
  5 nodes:  key → %5 → node
  add 2 nodes → now %7 → SAME key, DIFFERENT node

  Almost every key must move 🚚🚚🚚
```

Scale to 7 nodes → must use `% 7`. Same files now map to **different** nodes. In the essay’s example, **all 5 files** had to move.

| Event | With `mod N` |
|-------|----------------|
| Add/remove a node | Remap ~most keys |
| Cost | Massive data movement → often infeasible |

## The ring idea

1. Fix a huge hash space: `[0, total_slots)` — independent of node count.  
2. Hash each **node** (e.g. by host) onto a slot.  
3. Hash each **key** onto a slot.  
4. **Association:** key goes to the node whose slot is the first one **≥** key’s slot (wrap around to the start if needed).

```
              Hash ring (circle)

                    A
                   / \
                  /   \
                 D     B
                  \   /
                   \ /
                    C
                     ↑
              key lands here
                     │
                     └──► owned by next node
                          clockwise (say → D)

  Walk clockwise from key until you hit a node.
```

Hash function example (SHA-256, then mod fixed slots — **not** mod node count):

```python
def hash_fn(key: str, total_slots: int) -> int:
    hsh = hashlib.sha256(key.encode("utf-8")).hexdigest()
    return int(hsh, 16) % total_slots
```

## Scale up (add node K)

- Place K on the ring between its neighbors (say B and E).  
- Only keys in the arc **B → K** move: they used to go to E, now go to K.  
- Everything else stays put.

```
  BEFORE:  B --------→ E
           keys here go to E

  AFTER:   B ---→ K ---→ E
           only this arc    rest unchanged
           moves B→K→ from E to K
```

Migrate data for that arc from E → K, then register K.

## Scale down (remove node K)

- Keys that pointed at K move to K’s **clockwise neighbor** (E).  
- Only K’s keys move. Rest untouched.

```
  Remove K:  B ---→ K ---→ E
                    │
                    └── keys of K → E only
```

## Efficient lookup (arrays + binary search)

Don’t allocate an array of size `2^128`. Keep two parallel sorted arrays:

| Array | Holds |
|-------|--------|
| `keys[]` | Node positions on the ring (sorted) |
| `nodes[]` | Matching `StorageNode` objects |

```
  keys[]  (sorted positions):  [10, 40, 70, 95]
  nodes[]:                     [ A,  B,  C,  D ]

  lookup hash=55 → bisect → first ≥ 55 → 70 → node C
  lookup hash=99 → past end → wrap → node A
```

- **Assign key:** `bisect_right` into `keys` → first position ≥ hash; if past the end, wrap to index `0`. **O(log n)**.  
- **Add node:** hash host → `bisect` insert into both arrays; migrate the affected arc.  
- **Remove node:** find index → pop; migrate its keys to the next node.

Naive “walk right on a giant array” is O(hash_space) and uses insane memory — binary search on sorted node positions is the practical version.

## Why it matters

| Use | How consistent hashing helps |
|-----|------------------------------|
| Sharded DB / cache | Add cache box without rewriting the whole cache |
| Load balancing | Sticky-ish routing with minimal remapping |
| Peer-to-peer (BitTorrent) | Peers join/leave without reshuffling the world |
| CDN / edge caches (Akamai) | Object → edge node with stable ownership |

Average data moved on join/leave ≈ **k/n** of all keys.

## Bottom line

`mod N` couples the hash to **cluster size** → painful resharding.  
Consistent hashing couples keys to **neighbors on a fixed ring** → scale with **local** moves only.
