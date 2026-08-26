# What Matters in Production RAG

[Blog](https://arpitbhayani.me/blogs/rag-production) · Arpit Bhayani

## Remember this

> RAG = **retrieve** relevant chunks at query time → **stuff into the prompt** → LLM reasons over them (not its training memory).  
> Demo dies in prod on: bad **chunking**, **stale index**, embedding **model lock**, no **trace of why** those chunks were retrieved.  
> Fix with: doc↔chunk **registry** + content **hash**, **alias** cutovers, hybrid search + rerank, **chunk-level** observability.

## What this is about

**RAG** (Retrieval-Augmented Generation) grounds an LLM in *your* docs: policies, code, tickets. Tutorials (PDFs → Chroma → LangChain) look fine. Production fails quietly — wrong answer with full confidence because retrieval brought the **wrong** or **old** context. This essay is what you build **after** the demo: indexing that stays correct, and traces that answer “why did we retrieve that?”

## Two pipelines

| Pipeline | When | What |
|----------|------|------|
| **Indexing** (offline) | Background | Ingest → **chunk** → **embed** → store vectors + text + metadata |
| **Query** (online) | Per request | Embed question → nearest chunks → build prompt → LLM |

Retrieval math: **cosine similarity** between query vector `q` and chunk vector `d`. At scale use **ANN** (approx nearest neighbor), usually **HNSW** — layered graph, ~O(log n), tiny recall tradeoff.

```
User question
    → embed(query)     [same model as indexing]
    → vector search    [top-k chunks]
    → (optional rerank)
    → prompt = question + chunks
    → LLM answer
```

## Chunking (where demos silently fail)

Chunks must be **small enough** to be specific, **large enough** for a full thought.

| Approach | Idea |
|----------|------|
| Fixed size (e.g. 512 + overlap) | Simple; often cuts mid-sentence / splits Q from A |
| **Recursive** | Split paragraph → sentence → chars; keeps structure |
| **Semantic** | Boundary where adjacent-sentence similarity drops |
| **Structure-aware** | Code at functions (AST); legal at clauses; keep parent heading on child chunks |

Always store metadata: `doc_id`, section, page, timestamp, **content hash**.

## Embedding model lock

Every vector in the index was made by **one** model. Switch models → old vectors don’t live in the same space as new queries → **re-embed the whole corpus**.

Treat model choice like a **schema migration**. Store `embedding_model` + version on every chunk; assert it matches at query time so drift doesn’t go silent.

## Keeping the index fresh

A doc → 15 chunks = 15 vector IDs. An update is **not** one SQL `UPDATE`. You must:

1. Find all active chunk IDs for `doc_id`  
2. Delete those vectors  
3. Re-chunk (maybe 17 chunks now)  
4. Re-embed + insert  
5. Update a **registry** (Postgres works)

```
doc_chunk_registry: doc_id ↔ chunk_vector_id, content_hash, version, status
```

**Skip useless work:** hash content; if hash unchanged → don’t re-embed (title-only “updates”). Optional: hash per chunk and only redo changed sections.

### No-downtime index swaps

Partial reindex (crash at doc 6000/10000) → mixed versions, invisible to search.

**Alias pattern** (like Elasticsearch):

```
rag_index_2026_05_14   ← fully built + validated
rag_index_current      ← alias; flip atomically
```

Keep old index for rollback. For near-real-time: incremental upsert + `valid_from` metadata filter so staged chunks aren’t visible early.

Model upgrade: build **shadow** index → compare on a % of traffic → alias swap.

## Observability (retrieval vs LLM)

Bad answers often look like “LLM hallucinated” but the model faithfully used **bad context**. You need traces that show **which chunks** were retrieved.

```
rag_request
  ├── embedding.query
  ├── retrieval.vector_search   (+ chunk ids, scores, sources)
  ├── retrieval.rerank
  ├── prompt.assembly
  └── llm.generate
```

Log **index version** on every retrieval span — so “quality dropped Tuesday” can be tied to an index flip.

**Quality loop:** LLM-as-judge scores faithfulness (answer ⊆ context?) and relevance. Drill into low scores:

| Pattern | Likely cause |
|---------|----------------|
| Wrong document | Index corruption / model drift |
| Right doc, wrong section | Chunking boundaries |
| Right chunks, ignored | Generation problem |

Sample expensive “why is this relevant?” rationales (e.g. 1% traffic + 100% user flags).

## Production checklist (essay footnote)

1. **Indexing:** registry, content-hash skips, correct deletes, alias cutovers  
2. **Retrieval:** hybrid (vector + BM25) + cross-encoder **rerank**  
3. **Observability:** chunk-level attribution, quality metrics, index version on traces  

Without all three, staging works and prod serves **stale / wrong / deleted** text confidently.

## Bottom line

RAG is easy to demo and hard to operate. The product is not the LLM call — it’s a **correct, versioned index** plus the ability to **debug retrieval**.
