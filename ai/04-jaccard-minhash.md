# Jaccard similarity & MinHash

[Blog](https://arpitbhayani.me/blogs/jaccard-minhash) · Arpit Bhayani

## Remember this

> **Jaccard** = shared items ÷ all unique items between two sets → score in `[0, 1]`.  
> Exact Jaccard on millions of docs is too slow (every pair needs intersection/union).  
> **MinHash** = tiny fingerprint (signature) per set; compare fingerprints → **approximate** Jaccard, fast.  
> Magic: `Pr[same minhash] ≈ Jaccard`.

## What this is about (plain English)

You want to know: **how alike are these two bags of things?**

Examples: near-duplicate web pages, “users who bought similar products,” clustering docs by shared words/shingles.

**Jaccard** answers that for two **sets**.  
**MinHash** answers it **approximately** when you have too many sets to compare the hard way.

## Jaccard in one line

```
Jaccard(A, B) = |A ∩ B| / |A ∪ B|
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

### Tiny example
- A = `{cat, dog, bird}`  
- B = `{dog, bird, fish}`  
- Intersection = `{dog, bird}` (2)  
- Union = `{cat, dog, bird, fish}` (4)  
- Jaccard = **2/4 = 0.5**

## Problem at scale

Near-duplicate detection over **millions** of docs → compare every pair with full intersection/union → years of CPU.

So we **approximate** Jaccard instead of computing it exactly every time.

## MinHash — the trick

### One MinHash of a set
1. “Shuffle” the universe of items (cheaply: a hash like `(a*x + b) % c`, not a real shuffle).  
2. Look at items **in the set**.  
3. Keep the one with the **smallest** shuffled value → that number is `minhash(S)`.

```python
def minhash(s: set) -> int:
    return min(permute_fn(e) for e in s)
```

### Surprising property
For a random permutation/hash:

```
Pr[ minhash(A) == minhash(B) ]  =  Jaccard(A, B)
```

So if you could measure “how often do they share the same minhash?”, you’d get Jaccard.

### Signature = many MinHashes
Run **k** different hash/permute functions → list of k mins = **signature**.

```
signature(A) = [h1_min, h2_min, ..., hk_min]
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
2. **MinHash** — turn that set into a short fingerprint (~100–200 numbers). Similar articles → similar fingerprints.  
3. **LSH** — don’t compare all fingerprints. Split each fingerprint into **bands**; put each band in a **bucket**. Only compare articles that share a bucket at least once.

```
millions of articles
  → shingles (sets)
  → MinHash signatures
  → LSH buckets  → only "maybe duplicates" pairs
  → (optional) exact check on candidates
```

Billions of comparisons → millions. Good enough beats perfect at this scale.

**Caveat:** word shingles fail across languages (English vs Japanese same event) — then you need other signals (vectors, entities, etc.).

## Bottom line

**Jaccard** = overlap fraction.  
**MinHash** = short signature so you can estimate that fraction without heavy set math at scale.  
**LSH** = only compare signatures that look like they might match (buckets), so dedupe at news scale is feasible.
