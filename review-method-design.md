# LLM-Assisted Code Review Methods

A reference guide to the five main approaches for integrating LLMs into your code review pipeline — from the simplest file-by-file pass to full semantic RAG over a monorepo.

---

## Overview

```
┌─────────────────────────────────────────────────────────────────────────┐
│                     LLM CODE REVIEW SPECTRUM                            │
│                                                                         │
│  CHEAPEST                                                    BEST       │
│  ◄──────────────────────────────────────────────────────────────►       │
│                                                                         │
│  Method 2      Method 1      Method 4      Method 3      Method 5      │
│  Diff-only  File-by-file   Two-pass    Dep-aware       RAG+Embed       │
│                            (combined)                                   │
│                                                                         │
│  Simple ◄──────────────────────────────────────────► Complex to build  │
└─────────────────────────────────────────────────────────────────────────┘
```

---

## Method 1 — File-by-File Review

> **Simplest approach.** Feed each changed file's diff and full current content individually.

### How it works

```
┌──────────────┐     ┌───────────────────────────────────────────┐
│   Git diff   │────►│  For each changed file:                   │
└──────────────┘     │                                           │
                     │  ┌─────────────────────────────────────┐  │
                     │  │ System: You are a code reviewer.    │  │
                     │  │         Review only changed lines.  │  │
                     │  │                                     │  │
                     │  │ User: File: internal/auth/token.go  │  │
                     │  │       Diff: <patch>                 │  │
                     │  │       Full file: <current content>  │  │
                     │  └─────────────────────────────────────┘  │
                     │              │                             │
                     │              ▼                             │
                     │       ┌────────────┐                       │
                     │       │ LLM Review │  ──► Review result   │
                     │       └────────────┘                       │
                     │                                           │
                     │  (repeat in parallel for each file)       │
                     └───────────────────────────────────────────┘
```

### Prompt structure

```
System: You are a code reviewer. Review only the changed lines.
User:   File: internal/auth/token.go
        Diff: <patch>
        Full file: <current content>
```

### Pros
- Simple to implement
- Most files fit comfortably within context
- Fully parallelizable across files

### Cons
- No cross-file awareness — the model has no idea how `token.go` is used by the rest of the codebase
- Cannot catch issues like "this function signature changed but 3 callers weren't updated"

### Best for
Style issues, logic bugs within a single file, and obvious security holes.

---

## Method 2 — Diff-Only Review

> **Cheapest approach.** Only send the patch hunks — no full file content.

### How it works

```
┌──────────────┐     ┌─────────────────────────────┐
│   Git diff   │────►│  Extract patch hunks only   │
└──────────────┘     └─────────────┬───────────────┘
                                   │
                                   ▼
                     ┌─────────────────────────────┐
                     │  @@ -10,6 +10,8 @@          │
                     │   func ValidateToken(...) {  │
                     │  -  return token == secret   │
                     │  +  if token == "" {         │
                     │  +    return ErrEmptyToken   │
                     │  +  }                        │
                     │  +  return token == secret   │
                     └─────────────┬───────────────┘
                                   │
                                   ▼
                            ┌────────────┐
                            │ LLM Review │ ──► Quick verdict
                            └────────────┘
                            (no surrounding context)
```

### Pros
- Very cheap and fast
- Works for huge PRs with many changed files

### Cons
- Model loses all context about what surrounds the changed lines
- False positives increase significantly — flags things that are perfectly fine in context

### Best for
**First-pass triage only.** Not a substitute for a real review.

---

## Method 3 — Dependency-Aware Review

> **Best quality.** Statically analyze related files before calling the LLM, then bundle them together as a cluster.

### How it works

```
┌──────────────┐
│   Git diff   │
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────────────────────────────┐
│  STATIC ANALYSIS PHASE (before any LLM call)                 │
│                                                              │
│  Changed file: service/order.go                              │
│       │                                                      │
│       ├── fetch imports ──► repository/order.go              │
│       │                     domain/order.go                  │
│       │                                                      │
│       └── fetch callers ──► handler/order_handler.go         │
│                                                              │
│  Go tooling: go/analysis  or  golang.org/x/tools/go/packages │
└──────────────────────┬───────────────────────────────────────┘
                       │
                       ▼  bundle all as one context cluster
       ┌───────────────────────────────────────┐
       │  service/order.go          (changed)  │
       │  repository/order.go       (import)   │
       │  domain/order.go           (import)   │
       │  handler/order_handler.go  (caller)   │
       └───────────────────┬───────────────────┘
                           │
                           ▼
                    ┌────────────┐
                    │ LLM Review │ ──► Deep, cross-file review
                    └────────────┘
                    (repeat per cluster)
```

### Pros
- Catches cross-file bugs, interface mismatches, and missed callers
- Much closer to how a human reviewer thinks
- Significantly higher signal-to-noise than Methods 1 and 2

### Cons
- More complex to build — requires a lightweight call graph or import graph
- Context windows fill up faster with larger clusters

### Go-specific tooling
```
go/analysis
golang.org/x/tools/go/packages
```
Both can build the dependency graph cheaply at review time.

### Best for
Any PR where interface contracts, function signatures, or shared types changed.

---

## Method 4 — Two-Pass Review

> **Best overall.** Combines fast triage with deep dependency-aware review in two sequential stages.

### How it works

```
┌──────────────┐
│   Git diff   │
└──────┬───────┘
       │
       ▼
┌──────────────────────────────────────────────────────────────────┐
│  PASS 1 — Fast Sweep  (parallel, cheap, small/fast model)        │
│                                                                  │
│  file_a.go ──► [small model] ──► SKIP     (trivial change)       │
│  file_b.go ──► [small model] ──► FLAG     (worth deeper look)    │
│  file_c.go ──► [small model] ──► CRITICAL (obvious bug/security) │
│  file_d.go ──► [small model] ──► SKIP                            │
│  file_e.go ──► [small model] ──► FLAG                            │
│                                                                  │
│  All files run simultaneously ─ this is pure triage              │
└──────────────────────────┬───────────────────────────────────────┘
                           │  filter: FLAG + CRITICAL only
                           ▼
┌──────────────────────────────────────────────────────────────────┐
│  PASS 2 — Deep Review  (sequential, expensive, large model)      │
│                                                                  │
│  file_b.go ──► [dep-aware context bundle] ──► [large model]      │
│                        │                          │              │
│                  imports + callers          detailed review       │
│                                                                  │
│  file_c.go ──► [dep-aware context bundle] ──► [large model]      │
│                        │                          │              │
│                  imports + callers          detailed review       │
│                        +                                         │
│                  file_e.go (FLAG)                                │
│                                                                  │
│  Spending tokens only where they matter                          │
└──────────────────────────────────────────────────────────────────┘
```

### Pass 1 output verdicts

| Verdict    | Meaning                          | Goes to Pass 2? |
|------------|----------------------------------|-----------------|
| `SKIP`     | Trivial change, no action needed | No              |
| `FLAG`     | Worth a deeper look              | Yes             |
| `CRITICAL` | Obvious bug or security issue    | Yes (priority)  |

### Pros
- Best cost/quality tradeoff
- Parallelizes the cheap work, serializes the expensive work
- Closely mirrors how GitHub Copilot PR review works under the hood

### Cons
- Two pipelines to build and maintain
- Latency of Pass 1 gates Pass 2 start

### Best for
Production pipelines where you need both speed and depth, with budget constraints.

---

## Method 5 — Semantic Chunking with RAG

> **Most scalable.** Embed the entire codebase into a vector store; retrieve relevant context at review time.

### How it works

```
┌──────────────────────────────────────────────────────────────────┐
│  OFFLINE — Codebase Indexing  (runs periodically)                │
│                                                                  │
│  entire codebase                                                 │
│       │                                                          │
│       ▼                                                          │
│  [embedding model]                                               │
│       │                                                          │
│       ▼                                                          │
│  ┌──────────────────────────────────────┐                        │
│  │  Vector Store                        │                        │
│  │  ┌──────────────────────────────┐    │                        │
│  │  │ chunk: auth/token.go:12-45   │    │                        │
│  │  │ chunk: auth/jwt_test.go:1-60 │    │                        │
│  │  │ chunk: middleware/auth.go    │    │                        │
│  │  │ chunk: ...                   │    │                        │
│  │  └──────────────────────────────┘    │                        │
│  └──────────────────────────────────────┘                        │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  ONLINE — Review Time  (runs per PR)                             │
│                                                                  │
│  Changed: func ValidateToken(ctx, token string) error            │
│       │                                                          │
│       ▼                                                          │
│  embed changed function                                          │
│       │                                                          │
│       ▼                                                          │
│  similarity search (top-K)                                       │
│       │                                                          │
│       ├──► existing auth tests                                   │
│       ├──► similar validation functions                          │
│       └──► usage examples across codebase                        │
│       │                                                          │
│       ▼                                                          │
│  bundle as context                                               │
│       │                                                          │
│       ▼                                                          │
│  ┌────────────┐                                                  │
│  │ LLM Review │ ──► Review informed by whole-codebase patterns   │
│  └────────────┘                                                  │
└──────────────────────────────────────────────────────────────────┘
```

### Retrieval query example

```
Changed: func ValidateToken(ctx, token string) error
→ retrieve: existing auth tests
            similar validation functions
            usage examples
→ bundle as context
→ send to LLM
```

### Pros
- Scales to monorepos with millions of lines
- Gives the model relevant patterns from the entire codebase, not just neighbors
- Can surface similar past bugs and related test coverage

### Cons
- Most complex to build and maintain
- Embedding freshness is a concern — stale embeddings on fast-moving codebases
- Retrieval quality depends heavily on chunking and embedding strategy

### Best for
Large codebases or monorepos where static import graphs become too expensive to compute, or when you want the model to reason about conventions and patterns across the entire project.

---

## Comparison Table

| Method                   | Cost     | Quality  | Cross-file | Complexity | Best for                        |
|--------------------------|----------|----------|------------|------------|---------------------------------|
| 1 — File-by-file         | Medium   | Medium   | ✗          | Low        | Style, in-file logic bugs       |
| 2 — Diff-only            | Lowest   | Low      | ✗          | Lowest     | First-pass triage only          |
| 3 — Dependency-aware     | High     | High     | ✓          | High       | Interface / cross-file changes  |
| 4 — Two-pass (combined)  | Balanced | Highest  | ✓          | Medium     | Production pipelines            |
| 5 — RAG + Semantic       | Variable | High     | ✓          | Highest    | Monorepos, pattern analysis     |

---

## Choosing the Right Method

```
Start here
    │
    ▼
Is the PR touching shared interfaces,
function signatures, or exported types?
    │
    ├── No ──► Small PR / single file?
    │              │
    │              ├── Yes ──► Method 1 (file-by-file)
    │              │
    │              └── No  ──► Method 2 for triage,
    │                          then Method 1 on flagged files
    │
    └── Yes ──► Working on a monorepo?
                   │
                   ├── Yes ──► Method 5 (RAG)
                   │
                   └── No  ──► Need production quality?
                                  │
                                  ├── Yes ──► Method 4 (two-pass)
                                  │
                                  └── No  ──► Method 3 (dep-aware)
```
