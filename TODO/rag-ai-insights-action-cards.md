# RAG-backed AI insights & action cards — implementation plan

This document describes how to evolve **Recent Activity** from a flat notification list and a **single generic AI sentence** (`GET /api/ai/suggestions`, which today summarizes a tiny slice of PRs/issues/messages) into **retrieval-augmented** analysis, **background jobs**, **structured action cards** on the frontend, and **per-suggestion lifecycle** (dismiss / tag / keep).

---

## 1. Problem statement (current vs desired)

| Today | Target |
|--------|--------|
| Integration sync pulls rich rows into SQLite (`integration_users`, `issues`, `pull_requests`, `notifications`, `messages`, `channels`, `comments`, `reactions`, …). | Same ingestion; **additional** pipeline turns that data into **searchable knowledge** and **actionable insights**. |
| Home “AI” is mostly one completion over a **small, ad-hoc** context (not full DB). | Model sees **relevant chunks** retrieved by embedding similarity (+ filters), not the whole DB in the prompt. |
| Recent activity ≈ **raw notifications** repeated in the UI. | **Cards**: title, severity, expandable body, **suggested reply**, **review notes** tied to diffs when available, **primary/secondary actions** (with safe execution paths). |
| No durable “insight” entity. | Persisted **`ai_suggestions`** (or similar) with **state**: active, dismissed, tagged (“keep”, “follow-up”, …), optional TTL. |

---

## 2. Storage choice: SQLite vs Turso for RAG

**Requirement:** run on **Windows, macOS, and Linux** (desktop Tauri + local API).

| Option | Role | Notes |
|--------|------|--------|
| **SQLite (embedded, same DB as today)** | Primary app DB + optional **vector extension** or **sidecar vector store**. | Simplest deployment: one file, no extra service. Use **`sqlite-vec`** or store embeddings in a BLOB table + approximate search, or **FTS5** for lexical fallback. Cross-platform if CGO/build tags are handled. |
| **Turso / libSQL** | Same SQL surface, optional **remote** sync later. | Good if you want **edge replication** or **hosted** dev DBs; local dev can use Turso CLI or embedded libSQL. Still cross-platform with their Go SDK. |
| **Hybrid** | App data in SQLite; **RAG index** in a dedicated SQLite file (e.g. `rag.db`) to simplify migrations and reindexing. | Lets you **wipe/rebuild** the RAG file without touching integration rows. |

**Recommendation for v1:** keep **one process, one primary SQLite** (or libSQL if you standardize on Turso), add tables: `rag_chunks`, `rag_embeddings` (or vector table), `rag_ingestion_cursors`, plus `ai_suggestions` for UI state. Revisit Turso when you need multi-device sync or hosted analytics.

---

## 3. RAG architecture (data flow)

```mermaid
flowchart LR
  subgraph ingest [Existing sync]
    Fetch[Scheduler / fetch workers]
    DB[(Integration tables)]
    Fetch --> DB
  end

  subgraph rag [RAG pipeline]
    Chunk[Chunker]
    Emb[Embedder]
    Vec[(Vector + metadata index)]
    DB --> Chunk --> Emb --> Vec
  end

  subgraph analyze [Analysis jobs]
    Job[Background analyzer]
    Vec --> Job
    DB --> Job
    Job --> Suggestions[(ai_suggestions)]
  end

  subgraph ui [Client]
    API[REST / WS]
    Suggestions --> API
    API --> Cards[Expandable cards]
  end
```

### 3.1 What gets chunked

- **Notifications**, **messages**, **comments**, **issue/PR descriptions**, **work items** — text-heavy rows.
- **Metadata** on each chunk: `source_table`, `integration_id`, `entity_id`, `created_at`, `type` (e.g. `pr_review_request`, `slack_mention`), optional **links** back to API (`/api/pull-requests/{id}`).

### 3.2 Chunking strategy

- Target **512–1024 tokens** per chunk (tune per embedder).
- **Overlap** 10–20% to avoid cutting sentences.
- **Deduplicate** by `(table, entity_id, content_hash)` so re-fetches do not explode the index.

### 3.3 Retrieval at query time

1. **Build a query string** from the *analysis intent* (e.g. “What needs the user’s attention in the last 24h across GitHub and Slack?”) plus optional **filters** (integration, time range, entity types).
2. **Embed** the query (same model as ingestion).
3. **Top-k** vector search (e.g. k=20), then **rerank** (cross-encoder optional later; start with score + recency).
4. **Inject** only those chunks (+ compact tabular facts if needed: e.g. last 3 comments for one PR) into the LLM context — **not** the full dataset.

### 3.4 “Tool use” without trusting the model with raw SQL

- **Preferred:** backend exposes **narrow tools**: `get_pr_details(id)`, `get_thread_messages(channel_id, limit)`, `list_open_prs(integration_id)` — implemented as **typed Go functions** that read SQLite. The model (or a **planner** step) picks tools **from a fixed catalog**; arguments are validated.
- **Optional second phase:** allow **read-only** SQL against a **restricted view** or **parameterized queries** only — higher risk; defer.

This gives “queries” in the product sense while keeping safety and determinism.

---

## 4. From dumb notifications to useful cards

### 4.1 Structured output from the analyzer

Each background run produces **0..N** records in `ai_suggestions` (or equivalent), e.g.:

- `id`, `created_at`, `updated_at`
- `title` (short), `summary` (expandable)
- `severity` / `category` (review, triage, security, follow-up)
- `evidence_chunk_ids` (FKs into `rag_chunks`) for **traceability**
- `proposed_actions[]`: `{ "type": "reply_slack", "draft": "...", "requires_confirmation": true }`
- `entity_refs[]`: `{ "table": "pull_requests", "id": "..." }` for deep links
- `state`: `active` | `dismissed` | `saved` (tagged)
- `tags[]` / `pinned_until` for “keep a while longer”

The **frontend** maps this to **expandable cards** (not one string per notification line).

### 4.2 Code review / diff-aware suggestions

When a PR has **stored diff or comment threads** (from integration fetch or an on-demand fetch):

- Chunk **per-file** or **per-hunk** comments with **positions** in metadata.
- Analyzer prompt asks for **concrete review comments** referencing **file paths**; store as structured items the UI can tick off.

If diffs are **not** in DB yet, plan a **lazy fetch**: card shows “Load diff for review” → backend pulls via integration → chunks → re-run **single-PR** mini-analysis.

---

## 5. Scheduler: how background AI analysis runs

Today the scheduler focuses on **integration fetch** (see `TODO/integration-fetch-and-actions.md`). RAG analysis should be a **separate loop** (or worker queue) to avoid blocking fetches.

| Mechanism | Purpose |
|-----------|---------|
| **Timer** (e.g. every 5–15 min, configurable) | “Sweep” mode: embed new rows since last cursor, then enqueue **AnalyzeBatch**. |
| **Event hook** | After `fetch_completed` (already broadcast), enqueue **AnalyzeDelta** for that `integration_id` only. |
| **Debounce** | If many fetches complete in a short window, coalesce into one job per tenant/workspace. |
| **Concurrency cap** | Max 1 embedding job + 1 analysis job at a time on laptop-class hardware; queue the rest. |

**Idempotency:** analysis jobs keyed by `(integration_id, time_bucket)` or **content hash** so retries do not duplicate cards.

**Failure:** log + optional **WS toast**; do not block the main app.

---

## 6. AI analysis job: step-by-step

1. **Ingestion phase (incremental):** read `rag_ingestion_cursors` per table → select new/updated rows → chunk → embed → upsert `rag_chunks`.
2. **Planning phase (optional, small model):** classify “what to look at” (e.g. urgent PRs vs chatter).
3. **Retrieval phase:** for each “theme” or one combined query, run vector search + tool calls to gather facts.
4. **Generation phase:** LLM outputs **strict JSON** matching `ai_suggestions` schema (use JSON mode / grammar if available).
5. **Persistence:** insert/update suggestions; **merge** with existing active suggestions (same `entity_refs` → update body instead of duplicating).

---

## 7. API → frontend contract

| Endpoint (illustrative) | Behavior |
|-------------------------|----------|
| `GET /api/v1/ai/suggestions` | List **active** suggestions (paginated); include `state`, `tags`. |
| `PATCH /api/v1/ai/suggestions/{id}` | **Dismiss**, **add tag**, **clear tag**, **extend keep-until**. |
| `POST /api/v1/ai/suggestions/{id}/actions/{action_id}/execute` | Run a **validated** integration action (reuse `ExecuteAction` patterns from existing integrations). |
| WebSocket (optional) | Push `suggestion_created` / `suggestion_updated` after background jobs. |

**Home page** replaces `getAISuggestions()` single string + duplicated notification lines with **card list** bound to this API; **Recent Activity** can remain raw notifications in a separate collapsible section or be **merged** with clear visual distinction (insight card vs raw event).

---

## 8. Frontend UX: dismiss vs tag

- **Dismiss:** removes card from default feed (soft-delete or `state=dismissed`); optional “Undo” snackbar.
- **Tag / Save:** e.g. “Keep 7 days” or star; filtered view “Saved”.
- **Expand:** accordion; show **evidence**, **draft reply** textarea (pre-filled), **primary button** (e.g. “Post comment” → confirm modal if `requires_confirmation`).

Local preference: mirror **server state** as source of truth so multiple clients stay consistent.

---

## 9. Phased rollout

| Phase | Scope |
|-------|--------|
| **P0** | `rag_chunks` + embeddings + incremental ingest; **one** background analysis job; **GET/PATCH** suggestions; minimal cards (title + summary + dismiss). |
| **P1** | Tool-calling for PR/message detail; structured **proposed_actions**; execute path behind confirmation. |
| **P2** | Diff-aware review chunks; reranking; per-user personalization (e.g. “my” mentions via `integration_users`). |

---

## 10. Open decisions

- **Embedding model** (local vs API): must align with **offline** requirement if product promises local-only.
- **Max tokens per analysis run** on low-end machines.
- **Multi-user / workspace** scoping if added later (partition RAG + suggestions by `workspace_id`).

---

## Related code / docs

- Current single-line AI: `GetAISuggestions` in `src/api/handlers.go` (context from small PR/issue/message samples).
- Scheduler / fetch flow: `TODO/integration-fetch-and-actions.md`.
- Integration data tables: `docs/DATABASE.md` (Integration Data Tables section).
