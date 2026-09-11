# Jaccard similarity & MinHash

[Blog](https://arpitbhayani.me/blogs/jaccard-minhash) · Arpit Bhayani

## Remember this

> **Jaccard** = shared items ÷ all unique items between two sets → score in `[0, 1]`.  
> Exact Jaccard on millions of docs is too slow (every pair needs intersection/union).  
> **MinHash** = tiny fingerprint (signature) per set; compare fingerprints → **approximate** Jaccard, fast.  
> Magic: `Pr[same minhash] ≈ Jaccard`.

## The story

You want to know how alike two shopping bags are.
Bag A: apples, bread, milk.
Bag B: apples, bread, eggs.
Shared items over all unique items — that’s Jaccard: “how much overlap?”

Now imagine millions of bags. Comparing every pair by dumping both on the table
and counting shared groceries would take forever.

MinHash is the clever shortcut: for each bag you roll a tiny fingerprint —
a short code that somehow still reflects what’s inside.
Comparing fingerprints is cheap. And here’s the magic:
the chance two fingerprints match is roughly the same as the real Jaccard overlap.
So you approximate “how similar?” without reading whole books side by side —
you compare fingerprints and trust the math enough for near-duplicates and clustering.

## What this is about (plain English)

You want to know: **how alike are these two bags of things?**

Examples: near-duplicate web pages, “users who bought similar products,” clustering docs by shared words/shingles.

**Jaccard** answers that for two **sets**.  
**MinHash** answers it **approximately** when you have too many sets to compare the hard way — like comparing fingerprints instead of reading two whole books side by side.

## Jaccard in one line

```
Jaccard(A, B) = |A ∩ B| / |A ∪ B|
              = shared items / all unique items in either bag
```

Everyday picture: two shopping baskets. How much of the *combined* grocery list is stuff both people bought?

```
  Basket A:  cat, dog, bird
  Basket B:  dog, bird, fish

       shared (∩)          all unique (∪)
       ┌──────┐            ┌─────────────────┐
       │ dog  │            │ cat dog bird    │
       │ bird │            │ fish            │
       └──────┘            └─────────────────┘
         2  ÷  4  =  0.5
```

| Score | Meaning |
|-------|---------|
| `0` | No overlap (disjoint) |
| `1` | Same set |
| `0.5` | Half the combined unique items are shared |

```python
def similarity_jaccard(a: set, b: set) -> float:
    return len(a.intersection(b)) / len(a.union(b))
```

**Dart analogy:** throw a dart at the combined region of A and B; chance it hits the **overlap** = Jaccard.

```
     ┌────────── A ──────────┐
     │         ┌─────┐       │
     │         │  ∩  │← dart│
     │         └─────┘       │
     │              ┌── B ───┤
     └──────────────┴────────┘
```

## Problem at scale

Near-duplicate detection over **millions** of docs → compare every pair with full intersection/union → years of CPU.

```
  n docs → n² pairwise Jaccard
  1,000,000 docs → ~5×10¹¹ comparisons  💥
```

So we **approximate** Jaccard instead of computing it exactly every time.

## MinHash — the fingerprint trick

Think of each document’s word-set as a hand. Instead of comparing every finger detail every time, you take a few **fingerprint measurements** once, then compare those short codes.

### One MinHash of a set
1. “Shuffle” the universe of items (cheaply: a hash like `(a*x + b) % c`, not a real shuffle).  
2. Look at items **in the set**.  
3. Keep the one with the **smallest** shuffled value → that number is `minhash(S)`.

```
  Set S = {cat, dog, bird}
       │
       ▼  pretend-shuffle with hash h1
  cat→41  dog→7  bird→99
       │
       ▼  keep the MINIMUM
  minhash_h1(S) = 7
```

```python
def minhash(s: set) -> int:
    return min(permute_fn(e) for e in s)
```

### Surprising property
For a random permutation/hash:

```
Pr[ minhash(A) == minhash(B) ]  =  Jaccard(A, B)
```

So if you could measure “how often do they share the same minhash?”, you’d get Jaccard. More similar sets → more often the same “first item after shuffle.”

### Signature = many MinHashes (the full fingerprint)
Run **k** different hash/permute functions → list of k mins = **signature**.

```
  Document A                     Document B
  ──────────                     ──────────
  signature:                     signature:
  [ 7, 22, 3, 91, ... ]          [ 7, 18, 3, 44, ... ]
       │                              │
       └──────── compare position-by-position ────────┘
                 agree on 2 of 4 → ~0.5 ≈ Jaccard
```

Approximate Jaccard:

```
(# of positions where signature A equals signature B) / k
```

Larger `k` → better estimate, more storage.

**Win:** compute signature **once per set**, then compare only **k** integers — not full set intersections.

## How good is it?

On sets that slowly go from disjoint → identical, MinHash tracks true Jaccard closely enough for near-duplicate / clustering work (essay’s plots).

## Where it shows up

Near-duplicate pages, plagiarism-ish detection, recommendation (similar item sets), large-scale clustering — anywhere “set overlap” matters and exact Jaccard is too expensive.

Related: [BM25](./02-bm25.md) ranks by **words**; MinHash/Jaccard measure **set overlap** (often of shingles/tokens).

## News aggregator: MinHash + LSH

[Tweet](https://x.com/arpit_bhayani/status/2025780181710073995) · Arpit Bhayani

### The problem (Google News–style)
Same story appears on 50 sites with slightly different wording. You must **dedupe** across millions of articles. Comparing every article to every other = **O(n²)** → too slow.

### Pipeline (plain)
1. **Shingle** — cut each article into overlapping word chunks (e.g. every 3 words in a row). Article → a **set** of shingles.  
2. **MinHash** — turn that set into a short **fingerprint** (~100–200 numbers). Similar articles → similar fingerprints.  
3. **LSH** (Locality-Sensitive Hashing) — don’t compare all fingerprints. Split each fingerprint into **bands**; put each band in a **bucket**. Only compare articles that share a bucket at least once — “only check people who landed in the same fingerprint drawer.”

```
  millions of articles
         │
         ▼
  ┌──────────────┐
  │  Shingle     │  overlapping 3-grams → sets
  └──────┬───────┘
         ▼
  ┌──────────────┐
  │  MinHash     │  short fingerprint per article
  └──────┬───────┘
         ▼
  ┌──────────────┐     band1 → bucket 42
  │  LSH bands   │──── band2 → bucket 7
  └──────┬───────┘     only compare same-bucket pairs
         ▼
  ┌──────────────┐
  │  Candidates  │ → optional exact Jaccard check
  └──────────────┘

  Billions of comparisons → millions. Good enough beats perfect.
```

**Caveat:** word shingles fail across languages (English vs Japanese same event) — then you need other signals (vectors, entities, etc.).

## Bottom line

**Jaccard** = overlap fraction (shared groceries ÷ combined list).  
**MinHash** = short fingerprint so you can estimate that fraction without heavy set math at scale.  
**LSH** = only compare fingerprints that share a drawer, so dedupe at news scale is feasible.
