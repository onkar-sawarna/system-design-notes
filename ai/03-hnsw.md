# HNSW — fast “find similar vectors”

[Pinecone guide](https://www.pinecone.io/learn/series/faiss/hnsw/) · Faiss series

## Remember this

> Exact nearest-neighbor over millions of embeddings is too slow.  
> **HNSW** = multi-layer **graph**: top = long jumps, bottom = fine neighbors.  
> Search: start high, greedily walk closer, drop a layer, repeat → ~**O(log n)**, high **recall** (usually finds *almost* the true nearest).  
> This is what most vector DBs use under RAG (see [RAG](./01-rag-production.md)).

## What this is about (plain English)

In RAG you turn text into a list of numbers (**embedding** / vector). “Find similar chunks” = find vectors **closest** to the query vector.

Brute force: compare the query to **every** vector. Fine for 1,000; terrible for 10,000,000.

**ANN** (Approximate Nearest Neighbor) = find neighbors that are *almost* as good, much faster.  
**HNSW** (Hierarchical Navigable Small World) is a top ANN index: a **graph** of vectors linked to nearby friends, stacked in **layers**.

## Everyday analogy: city road map

- **Bottom layer:** every street — accurate but slow if you start wrong.  
- **Top layers:** highways — few roads, big jumps across the city.  

You enter on a highway, drive toward the destination, exit to smaller roads, then local streets. Same idea as a **skip list** (long links on top, short links below).

## How search works

1. Enter at the **top** layer (long links).  
2. From your current point, look at linked “friends”; **move** to the one **closest** to the query.  
3. Repeat until no friend is closer → local best on this layer.  
4. **Drop** to the same point one layer down; repeat.  
5. Stop at **layer 0** (densest, shortest links) — that vertex (or its neighborhood) is your answer.

You never scan the whole dataset — you **walk** the graph.

```
Layer 2:  A -------- C -------- F     ← long jumps
Layer 1:  A -- B -- C -- D -- F
Layer 0:  … many short neighbor links …  ← precise
```

## Where the ideas came from

| Idea | Borrowed into HNSW |
|------|---------------------|
| **Probability skip list** | Layers; long skips up top |
| **Navigable Small World (NSW)** | Graph of “friends”; greedy walk to nearer nodes |

NSW alone struggles on huge graphs (stop too early in sparse areas). **Hierarchy** fixes that: start with long-range / high-connectivity links.

## Building the graph (intuition)

- Insert vectors one by one.  
- Each vector is randomly assigned a **max layer** (most sit only on layer 0; few reach the top).  
- On each layer it joins, link it to ~**M** nearest neighbors already there.  
- Caps: `M_max` / `M_max0` so the graph doesn’t become too dense (layer 0 often allows ~`2M` links in Faiss).

## Key parameters (Faiss-style)

| Param | Meaning | Effect |
|-------|---------|--------|
| **`M`** | Links added per insert (neighbors) | Higher `M` → better recall, more memory, slower build |
| **`efConstruction`** | Candidate list size while **building** | Higher → better graph quality, slower build |
| **`efSearch`** (ef) | Candidate list size while **searching** | Higher → better recall, slower queries |

Rule of thumb from the paper / guide: level multiplier `m_L ≈ 1/ln(M)`.

Faiss sketch:

```python
index = faiss.IndexHNSWFlat(d, M)  # d = vector dimension
index.hnsw.efConstruction = 40
index.add(xb)
index.hnsw.efSearch = 16
D, I = index.search(xq, k)
```

## Tradeoffs

| Want | Cost |
|------|------|
| Faster search | Lower `efSearch` / `M` → may miss true nearest (**recall** drops) |
| Higher recall | Raise `efSearch` / `M` / `efConstruction` → RAM + build time |

HNSW is **in-memory** graph-heavy — fantastic latency; watch memory at huge scale.

## How this fits RAG

```
query text → embed → HNSW search → top-k chunk IDs → stuff into LLM prompt
```

BM25 finds **same words**. HNSW finds **similar meaning** (nearby vectors). Hybrid = both.

## Bottom line

HNSW = **highway then streets** over your embeddings. Approximate, fast, usually accurate enough that production RAG depends on it.
