# Project Knowledge

Keep durable project knowledge small, inspectable, and subordinate to the current repository.

## Four Information Planes

1. **Current source**: code, configuration, tests, schemas, and live contracts. This is the authority for present behavior.
2. **Curated knowledge**: verified decisions, constraints, integration behavior, and operational facts under `.agent/knowledge/`.
3. **Session checkpoints**: opt-in handoff notes under `.agent/checkpoints/`. They help resume work but are never authoritative.
4. **Derived data**: rebuildable indexes and summaries under `.agent/generated/`, `.agent/brain/`, or `.agent/cache/`.

Do not move information between these planes automatically. In particular, do not treat transcripts, tool output, or a generated summary as durable project truth.

## Write Durable Records (Active Delivery Policy + Lane Snapshots)

Create or update a knowledge record only when a verified fact will matter again. Keep cross-thread operational continuity in two concise places instead of writing an endless chronological project diary:

1. **Active Stage & Delivery Policy (top of `.agent/knowledge/knowledge_index.md`)**: 3 bullets stating **Current Delivery Flow** (what happens after code changes now, e.g., Google Play Testing AAB + App Store TestFlight IPA), **Superseded Flows** (retired habits from earlier threads such as auto-uploading web APKs), and **Next Horizon** (what the project should prioritize next). Overwrite in place whenever the workflow shifts.
2. **Independent Operational Lanes (`.agent/knowledge/<lane>.md`, e.g., `ios-testflight.md`, `android-release.md`, `backend-vps.md`)** routed from `knowledge_index.md`.

Keep each `<lane>.md` file concise (< 100 lines):
- **Current State Snapshot**: active Bundle IDs, versions/build numbers, release commands, endpoints, ports, non-secret service topology, superseded practices, and invariants. Overwrite superseded state in place.
- **Recent Changes**: keep at most the 5 most recent verified operational milestones, pruning older entries that Git history already captures.

Recommended metadata when freshness or scope matters:

```yaml
---
title: Authentication contract
scope: backend/auth
status: active
verified: 2026-08-18
sources:
  - src/auth/session.ts
supersedes: null
---
```

Record:

- The stable fact, decision, constraint, or integration behavior.
- Its scope and exceptions.
- Evidence or provenance.
- A freshness date or revisit trigger when the fact can expire.
- A pointer to the superseded record instead of silently rewriting history.

Never record secrets, credentials, private transcripts, raw logs, or guesses.

## Retrieve Selectively

1. Start with current code and the user's active request.
2. Use `.agent/knowledge/knowledge_index.md` for curated high-value routes.
3. Use `.agent/generated/knowledge-index.md` only as a rebuildable inventory.
4. Open only the record relevant to the task.
5. Verify stale or consequential claims against source before acting.

Lexical file search is the zero-dependency default. Semantic, vector, graph, or full-text indexes are optional accelerators and never canonical.

## Preserve User Ownership

- Updates must merge knowledge files without overwriting existing project records.
- Do not delete, rename, migrate, or prune knowledge automatically.
- Do not capture environment values, conversations, or tool output automatically.
- Keep generated files out of version control unless the project explicitly chooses otherwise.
