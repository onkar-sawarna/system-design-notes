# System Design Notes

Short notes from Arpit Bhayani (Asli Engineering) plus primary docs (Redis, AWS, MySQL, …).

**How to read a note:** “Remember this” is the 10-second summary. **The story** is the plain-English walkthrough (analogy / everyday scenario). **What this is about** explains the topic in everyday English. Look for **ASCII diagrams** next to the hard ideas. **Bottom line** is the takeaway.

```
system-design-notes/
├── prerequisites/   ← System Design Masterclass pre-reqs
├── concurrency/     ← Concurrency in Depth
├── databases/       ← DB types & internals
├── distributed/     ← failure detection, cluster plumbing
├── auth/            ← tokens, sessions, identity
├── case-studies/    ← real-world designs (CDN, Postgres, …)
├── networking/      ← DNS, internet plumbing
├── fundamentals/    ← language / OS basics (C I/O, …)
├── ai/              ← RAG, LLM production patterns
└── prototypes/      ← runnable implementations of the designs
```

## Folders

| Folder | Focus | Notes |
|--------|--------|--------|
| [prerequisites/](./prerequisites/) | [Pre-requisites playlist](https://www.youtube.com/playlist?list=PLsdq-3Z1EPT36NJXTutvKcreetuHCr9a-) | sync/async, indexes, sharding, … |
| [concurrency/](./concurrency/) | [Concurrency in Depth](https://www.youtube.com/playlist?list=PLsdq-3Z1EPT3VjDhjMb5yBsgn0wn2-fjp) | mutex, blocking queues, … |
| [databases/](./databases/) | DB datatypes & internals | datetime, CHAR/TEXT, indexes, Redis, DynamoDB, MySQL txn, … |
| [distributed/](./distributed/) | Failure detection & coordination | heartbeats, Prometheus, consistent hashing, … |
| [auth/](./auth/) | Tokens & identity | JWT, Gravatar, … |
| [case-studies/](./case-studies/) | Production systems | Giphy CDN, OpenAI Postgres, … |
| [networking/](./networking/) | Internet plumbing | DNS, CDN, S3 performance, … |
| [fundamentals/](./fundamentals/) | Language / OS basics | C file I/O, … |
| [ai/](./ai/) | LLM / RAG in production | RAG, BM25, HNSW, MinHash, … |
| [prototypes/](./prototypes/) | Running code for the notes | sqlite connection pool, … |

One video / doc at a time — say which folder + topic next.
