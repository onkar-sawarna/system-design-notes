# What Matters in Production RAG

[Blog](https://arpitbhayani.me/blogs/rag-production) · Arpit Bhayani

## Remember this

> RAG = **retrieve** relevant chunks at query time → **stuff into the prompt** → LLM reasons over them (not its training memory).  
> Demo dies in prod on: bad **chunking**, **stale index**, embedding **model lock**, no **trace of why** those chunks were retrieved.  
> Fix with: doc↔chunk **registry** + content **hash**, **alias** cutovers, hybrid search + rerank, **chunk-level** observability.

## The story

Imagine a brilliant intern who has read the whole internet but never opened *your* company handbook.
You ask: “What’s our refund policy for annual plans?”
Without help, they guess from vibes — and guess wrong.

RAG is you running to the filing cabinet first.
You pull the three most relevant pages, put them on the desk, and only *then* ask the intern to answer.
They still write the reply; they just aren’t inventing your policy from thin air.

In production the filing cabinet gets messy: pages torn in half the wrong way (bad chunking),
old memos still in the drawer (stale index), or nobody can say *why* those three pages were chosen.
The “remember this” fixes are how you keep the cabinet honest when the handbook changes every week.

## What this is about

**RAG** (Retrieval-Augmented Generation) is how you stop an LLM from guessing when it should use *your* docs — policies, code, tickets.

Everyday picture: the model is a smart intern with a good memory of the internet, but a terrible memory of your company’s handbook. RAG is handing them the right pages **right before** they answer.

```
  YOUR DOCS (handbook, tickets, code)
           │
           ▼
  ┌─────────────────┐
  │  Index (library │   offline: cut into pages, file them
  │   of "pages")   │
  └────────┬────────┘
           │ at question time: pull the right pages
           ▼
  ┌─────────────────┐
  │  Prompt         │ = question + those pages
  └────────┬────────┘
           ▼
  ┌─────────────────┐
  │  LLM answers    │  using the pages, not vibes
  └─────────────────┘
```

Tutorials (PDFs → Chroma → LangChain) look fine. Production fails quietly — wrong answer with full confidence because retrieval brought the **wrong** or **old** context. This essay is what you build **after** the demo: indexing that stays correct, and traces that answer “why did we retrieve that?”

## Two pipelines

Think of a **library** with two jobs: (1) shelve new books correctly, (2) fetch the right shelves when someone asks a question.

| Pipeline | When | What |
|----------|------|------|
| **Indexing** (offline) | Background | Ingest → **chunk** → **embed** → store vectors + text + metadata |
| **Query** (online) | Per request | Embed question → nearest chunks → build prompt → LLM |

```
INDEXING (shelving)              QUERY (fetching)
───────────────                  ───────────────
Doc                              User question
 │                                │
 ▼                                ▼
Chunk into "pages"               Embed question
 │                                │  (same "measuring stick"
 ▼                                │   as shelving used)
Embed each page ───────────────► Vector search (nearest pages)
 │                                │
 ▼                                ▼ (optional: rerank)
Store: vector + text             Prompt = Q + pages
  + metadata                      │
                                  ▼
                                 LLM answer
```

Retrieval math: **cosine similarity** between query vector `q` and chunk vector `d` — “how close are these two arrows in meaning-space?” At scale use **ANN** (approx nearest neighbor), usually **HNSW** — layered graph, ~O(log n), tiny recall tradeoff. See [HNSW](./03-hnsw.md).

## Chunking (where demos silently fail)

Chunks are the “pages” you file. They must be **small enough** to be specific, **large enough** for a full thought. Cut badly and search finds the wrong paragraph every time.

```
BAD: one giant blob                  GOOD: sensible pages
──────────────────                   ────────────────────
┌──────────────────┐                 ┌────────┐ ┌────────┐
│ Whole PDF as one │  → search      │ Q&A #1 │ │ Q&A #2 │
│ noisy vector     │    is mush     └────────┘ └────────┘
└──────────────────┘                 keep heading on kids
```

| Approach | Idea (plain) |
|----------|----------------|
| Fixed size (e.g. 512 + overlap) | Slice every N tokens; simple; often cuts mid-sentence / splits Q from A |
| **Recursive** | Try paragraph → then sentence → then chars; keeps structure longer |
| **Semantic** | Cut where “this sentence stopped being about the same thing” |
| **Structure-aware** | Code at functions (AST); legal at clauses; keep parent heading on child chunks |

Always store metadata: `doc_id`, section, page, timestamp, **content hash** (a fingerprint of the text so you know if it changed).

## Embedding model lock

Every vector in the index was made by **one** model — one “measuring stick” for meaning.

Switch models → old vectors don’t live in the same space as new queries → **re-embed the whole corpus**. Like relabeling every shelf with a new catalog system: half-done = chaos.

```
  Model A vectors          Model B query
  ────●────●────           ────?────
       same space?  NO → garbage nearest neighbors
```

Treat model choice like a **schema migration**. Store `embedding_model` + version on every chunk; assert it matches at query time so drift doesn’t go silent.

## Keeping the index fresh

A doc → 15 chunks = 15 vector IDs. An update is **not** one SQL `UPDATE`. You must:

1. Find all active chunk IDs for `doc_id`  
2. Delete those vectors  
3. Re-chunk (maybe 17 chunks now)  
4. Re-embed + insert  
5. Update a **registry** (Postgres works) — the card catalog that maps book → shelf IDs

```
doc_chunk_registry (card catalog)
─────────────────────────────────
  doc_id  ↔  chunk_vector_id
          ↔  content_hash
          ↔  version, status
```

**Skip useless work:** hash content; if hash unchanged → don’t re-embed (title-only “updates”). Optional: hash per chunk and only redo changed sections.

### No-downtime index swaps

Partial reindex (crash at doc 6000/10000) → mixed versions, invisible to search — some shelves old, some new, nobody notices until answers go weird.

**Alias pattern** (like Elasticsearch): build the new library in the back room, then flip the front door sign in one move.

```
  BACK ROOM                      FRONT DOOR
  ─────────                      ──────────
  rag_index_2026_05_14  ──OK──►  rag_index_current  (alias)
  (fully built)                  users only hit this

  Flip alias = cutover. Keep old index for rollback.
```

For near-real-time: incremental upsert + `valid_from` metadata filter so staged chunks aren’t visible early.

Model upgrade: build **shadow** index → compare on a % of traffic → alias swap.

## Observability (retrieval vs LLM)

Bad answers often look like “LLM hallucinated” but the model faithfully used **bad context** — like an intern quoting the wrong memo. You need traces that show **which chunks** were retrieved.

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
2. **Retrieval:** hybrid (vector + [BM25](./02-bm25.md)) + cross-encoder **rerank**  
3. **Observability:** chunk-level attribution, quality metrics, index version on traces  

Without all three, staging works and prod serves **stale / wrong / deleted** text confidently.

## Bottom line

RAG is easy to demo and hard to operate. The product is not the LLM call — it’s a **correct, versioned index** (a trustworthy library) plus the ability to **debug retrieval** (see which pages you handed the intern).
