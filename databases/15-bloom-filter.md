# Bloom filter — “probably in the set?”

[KDnuggets](https://www.kdnuggets.com/2016/08/gentle-introduction-bloom-filter.html) · Bugra Akyildiz

## Remember this

> Tiny bit array that answers: **is this item in my set?**  
> **No** → definitely not (never wrong).  
> **Yes** → **probably** yes (can be a **false positive**).  
> Never false negatives. Super space-cheap vs storing all keys. Used a lot with [SSTables](./14-sstable.md) / LSM to skip disk files.

## The story

Imagine a nightclub with a million past guests. Storing every name on a clipboard eats a suitcase of paper. Instead you keep a strip of light switches (**bit array**).

When “dog” enters, you flip a few switches ON (chosen by hash math). Ask “is dog on the list?” — if any of dog’s switches is OFF → **definitely never entered**. If all are ON → **probably** yes — maybe “sheep” flipped the same switches by accident (**false positive**).

You never get a false “no” for someone who really was added. Databases love this in front of SSTables: “probably not in this file?” → skip a disk read. Tiny RAM, occasional wasted peek, never miss a real hit when the answer is no.

## What this is about (plain English)

You have a huge set (millions of keys, URLs, emails). Checking membership with a full hash set stores every item → lots of RAM.

A **Bloom filter** stores only a compact **bit array**. You trade a little chance of “I think it’s there but it isn’t” for **huge space savings**.

Whenever membership checks matter and space matters → consider a Bloom filter.

```
Light-switch metaphor:

  A row of switches (bits), all start OFF (0).

  Add "dog"  → flip a few switches ON
  Ask "dog"  → those switches still ON? → "probably yes"
  Ask "pig"  → one of its switches is OFF? → "definitely no"
  Ask "sheep"→ all its switches ON by accident → false positive
               (you say yes, but sheep was never added)
```

## How it works

1. Bit array of size `N`, all zeros.  
2. `k` independent hash functions.  

**Add `x`:** set bits at `h1(x)`, `h2(x)`, …, `hk(x)` to `1`.  

**Check `x`:** look at those same `k` bits.  
- Any bit is `0` → **definitely not** in the set.  
- All bits are `1` → **probably** in the set (might be collisions from other items).

```
Bit array (switches):

  index:  0  1  2  3  4  5  6  7  …
  bits:  [0][0][0][0][0][0][0][0] …

Add "dog"  (hashes land on 1, 4, 6):

         [0][1][0][0][1][0][1][0] …
              ^        ^     ^
             ON       ON    ON

Ask "pig"  (hashes 2, 4, 7) — bit 2 is still 0 → DEFINITELY NO

Ask "sheep" (hashes 1, 4, 6 by unlucky collision) — all ON → PROBABLY YES
                                                      (false positive)
```

```
Decision rule:

  any switch OFF  →  No  (trust it)
  all switches ON →  Yes (maybe; check the real store if it matters)
```

More hash functions / larger array → fewer false positives, but more CPU and faster fill-up.

## Properties that surprise people

| Property | Meaning |
|----------|---------|
| Probabilistic | False positives allowed; rate is tunable |
| Deterministic answers | Same filter + same item → always same yes/no “probably” |
| No false negatives | If it says no, trust it |
| Can’t list members | Hashes destroyed the original values |
| Hard to delete | Clearing a bit might break other items that shared it |

```
Why delete is hard:

  "dog" turned ON bits 1,4,6
  "cat" turned ON bits 4,5,7   ← shares bit 4

  Clear bit 4 to "remove dog"?  →  you also break "cat"
```

You usually pick **capacity** + **desired error rate** up front (or use a *scalable* Bloom filter variant).

## Pros / cons

**Pros:** tiny vs hashmap of full keys; fast enough for “maybe touch disk?” gates.  

**Cons:** false positives; size planned ahead; slower than a plain hashmap; no delete / no export of members.

## Where you’ve seen it

- Cassandra/Scylla: Bloom filter per SSTable — “key definitely not here → skip this file”  
- Caches, CDNs, spell-check-ish sets, “have we seen this URL?”  

```
SSTable skip (why Bloom filters matter in LSM):

  Read key "alice"
       │
       ├─ SSTable-1 Bloom?  "no"  → skip file (no disk read)
       ├─ SSTable-2 Bloom?  "yes" → maybe open file / check index
       └─ SSTable-3 Bloom?  "no"  → skip

  False positive = one extra file check (cheap)
  False negative = would skip a file that has the key (BAD — Bloom never does this)
```

## Bottom line

**Bloom filter = space-cheap maybe-set.**  
**No** is certain. **Yes** means “check the real store.” Perfect when wrong “yes” is cheap and wrong “no” would be bad.
