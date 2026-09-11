# HyperLogLog and cardinality estimation

[Video](https://www.youtube.com/watch?v=tOsb-tFoPCg) · ~13 min · Arpit Bhayani (Redis Internals)  
[Redis docs](https://redis.io/docs/latest/develop/data-types/probabilistic/hyperloglogs/)

## Remember this

> Need **how many unique?** on a huge stream — not the actual IDs.  
> Exact set = huge RAM. **HyperLogLog** ≈ count in **~KB**, ~**0.81%** error (Redis).  
> Core idea (Flajolet–Martin): hash each item → track **rightmost set bit** rarity → estimate `~2^B`.  
> Redis: **PFADD** / **PFCOUNT** / **PFMERGE**. Stored as a string (raw bytes); sparse → dense.

## The story

YouTube asks: “How many **unique** people watched this video today?”  
Naive answer: put every user ID in a set, then `SCARD`. Perfect count — until the set is millions of IDs and eats RAM for an answer you only need as a **number**.

HyperLogLog is the cheat sheet: you **don’t store who’s there**. You keep a tiny probabilistic sketch. Ask “about how many unique?” → get ~millions ± a percent, in roughly **12 KB** worst case in Redis. Same family of trade-off as a [Bloom filter](./15-bloom-filter.md): give up exactness, keep space tiny.

## What this is about

**Cardinality** = number of distinct elements in a stream (with duplicates).

| Approach | Memory | Accuracy |
|----------|--------|----------|
| `SET` + count | Grows with uniques | Exact |
| HyperLogLog | ~constant (KB) | Approximate |

Use when you care about **counts** (DAUs, unique searches, unique IPs) and can live with small error — not when you need the actual member list.

## Redis API (PF = Philippe Flajolet)

| Command | Job |
|---------|-----|
| **PFADD** key elements… | Observe element(s) into the HLL |
| **PFCOUNT** key [key…] | Estimated unique count (union if multiple keys) |
| **PFMERGE** dest source… | Merge sketches → estimate uniques across streams |

Feels like a set (`SADD` / `SCARD`) but the structure **does not contain the elements**.

```
stream: 1 2 3 2 3 4 1 2 3 1
exact set → {1,2,3,4} → 4
HLL      → ~4 (might say 3 or 5) in tiny space
```

## Intuition — Flajolet–Martin

Deep dive: [Flajolet–Martin essay note](./19-flajolet-martin.md).

1. Hash each item → near-**uniform** integer (e.g. MurmurHash).  
2. Look at the hash in binary; find the **rightmost set bit** position `ρ` (how “rare” that pattern is).  
3. Mark that bit in a small filter / keep max rarity seen.

Probability intuition (uniform bits):

| Rightmost set bit at | Rough probability |
|----------------------|-------------------|
| bit 0 | 1/2 |
| bit 1 | 1/4 |
| bit 2 | 1/8 |
| bit k | ~1 / 2^(k+1) |

Seeing a rare pattern (high `ρ`) suggests you’ve seen **many** distinct hashes. First unset / max rarity ≈ estimate **~2^B** uniques. Paper-style correction (video cites ~`2^B / 0.77351`) plus **multiple hashes** / averaging (or better means) cuts variance → HyperLogLog family.

```
apple  → hash 7  = 111  → rightmost 1 at bit 0 → mark 0
banana → hash 4  = 100  → rightmost 1 at bit 2 → mark 2
banana again → same hash → same mark (duplicates don’t inflate)

Filter bits set → first “never seen” rarity ≈ estimate of |set|
```

## Redis implementation notes (from the video)

- Algorithm foundation = Flajolet–Martin / HyperLogLog papers; Redis details live in `hyperloglog.c`.  
- Two encodings: **sparse** (few items, tiny) → **dense** (~12 KB) as cardinality grows.  
- Backing type is a Redis **string** (raw bytes) — a byte filter, not a fancy object type.  
- Redis dense HLL: **16,384 registers** (14-bit bucket index); std error ≈ `1.04/√m` ≈ **0.81%**.

## When to use / not

| Use | Avoid |
|-----|--------|
| Unique visitors / plays / queries per day | Need exact count for billing |
| Merge daily sketches into weekly (`PFMERGE`) | Need “**which** users?” — HLL never stores IDs |
| Analytics dashboards | Tiny cardinalities where a real set fits easily |

## Bottom line

HyperLogLog = **approximate unique counter**. Hash → rarity of set bits → tiny sketch → `~2^B` estimate. Redis exposes it as PF* commands so you trade a little accuracy for **orders of magnitude less memory** than an exact set.
