# Flajolet–Martin — count distinct with tiny memory

[Essay](https://arpitbhayani.me/blogs/flajolet-martin) · Arpit Bhayani · 1985 paper by Philippe Flajolet & G. Nigel Martin  
See also: [HyperLogLog in Redis](./18-redis-hyperloglog.md)

## Remember this

> Exact uniques = store every id → **O(n)** RAM.  
> **Flajolet–Martin** ≈ uniques in **one pass**, **O(log m)** bits, using hash + **rightmost set bit**.  
> Estimate ≈ **`2^b / φ`** (`φ ≈ 0.77351`); multiple hashes → less error.  
> Ancestor of **HyperLogLog** (Redis `PF*`).

## The story

A stream rolls by: `4, 1, 7, 4, 2, 7, 6, 5, 3, 2, 4, 7, 1`. How many **different** numbers? Easy answer: put them in a Set → **7**. Perfect — until the stream is billions of clicks and your Set melts the machine.

Flajolet and Martin (1984/85) asked: what if “about 7” is good enough? Keep a **tiny bit vector**, not the ids. Hash each value so bits look random. Rare hash patterns (many trailing zeros / a high rightmost-1) only show up after you’ve seen **lots** of distinct items — like only hearing a very rare coin-flip streak after many flips. Track which rarities you’ve seen → guess the crowd size as roughly a power of two.

Same job as Redis HyperLogLog; FM is the **original** probabilistic count-distinct idea HLL builds on.

## What this is about

**Count-distinct / cardinality:** given a stream (duplicates allowed), output how many unique values — as efficiently as possible.

Used in DB optimizers, networking, analytics, mining — anywhere “how many unique X?” on a firehose.

| Approach | Space | Accuracy |
|----------|-------|----------|
| `set(elements)` / hash table | **O(n)** | Exact |
| Flajolet–Martin | **O(log m)** | Approximate |

```
Stream:  4  1  7  4  2  7  6  5  3  2  4  7  1
Unique:  {1,2,3,4,5,6,7}  →  cardinality = 7

Exact:   remember every unique id
FM:      remember only “what bit patterns have I seen?”
```

## The intuition (probability)

Assume hashes look like random bits. For a random number:

| Rightmost **set** bit at position | Probability |
|-----------------------------------|-------------|
| 0 (…x1) | 1/2 |
| 1 (…x10) | 1/4 |
| 2 (…x100) | 1/8 |
| k | ~1 / 2^(k+1) |

Rarer patterns (bigger `k`) need more distinct hashes before you expect to see them. So:

- If you’ve never seen rarity `b` or higher → you probably don’t have ~`2^b` uniques yet  
- First **never-seen** rarity (rightmost **unset** in the bit vector) → estimate **~`2^b`** uniques

```
  Many distinct hashes
       │
       ▼
  more chance of a hash ending in …0001, …00001, …
       │
       ▼
  highest rarity seen ≈ log2(cardinality)
```

## Making the stream “uniform”

Real data is lumpy (many similar ids). Hash first (multiplicative hash into a big range, e.g. `2^64`) so bit patterns behave like random:

```
  y = (a * x + b) mod (2^L)     # a, b odd; L large (e.g. 64)
```

Duplicates hash the same → same rightmost bit → **counting the same id a million times doesn’t inflate** the estimate. Only **new** patterns move the vector.

## The procedure

1. Bit vector of length `L` (e.g. 64), all zeros.  
2. For each stream element `x`:  
   - `y = hash(x)`  
   - `k =` position of **rightmost set bit** in `y`  
   - set bit `k` in the vector  
3. After the stream: `b =` position of **rightmost unset** bit in the vector  
4. Estimate cardinality ≈ **`2^b`** (then correct by **`φ ≈ 0.77351`**: divide by φ in the classic paper)

```
  hashes → mark ρ (rightmost 1) in vector

  vector bits:  [1][1][1][0][0]…
                 0  1  2  3  ← positions
                          ▲
                   rightmost 0 at b=3  →  ~2^3 = 8 uniques
```

Pseudocode shape (from the essay):

```
L = 64
vector = 0
for x in stream:
    y = hash_fn(x)           # uniform in [0, 2^L)
    k = rightmost_set_bit(y)
    set_bit(vector, k)
b = rightmost_unset_bit(vector)
return 2 ** b                # then / φ in the full algorithm
```

**Error:** single hash → noisy. **Average several independent hashes** (or better estimators) → much tighter. That path leads toward **HyperLogLog** (many small registers, harmonic mean, etc.).

## Real check (essay)

On *The Jungle Book* token stream: exact unique tokens **7150**; FM approximation **~7606** — close enough for many analytics jobs, tiny state vs storing 7150 strings in a set for the *count alone*.

## FM → HyperLogLog → Redis

```
  Flajolet–Martin (1985)     one bit-vector, 2^b
           │
           ▼
  HyperLogLog family         many registers, lower variance
           │
           ▼
  Redis PFADD / PFCOUNT      ~12 KB, ~0.81% std error
```

## Bottom line

**Flajolet–Martin** = one-pass, tiny-memory **approximate** count-distinct. Hash → track rare **rightmost set bits** → estimate **`~2^b`**. Duplicates don’t hurt. Redis HyperLogLog is the production descendant of this idea.
