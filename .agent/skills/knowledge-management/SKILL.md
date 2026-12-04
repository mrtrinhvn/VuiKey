---
name: knowledge-management
description: Maintain project knowledge about architecture, integrations, constraints, and operations. Use when verified facts become reusable or stale; do not use to store secrets or transient notes.
---

# Durable Project Knowledge

Treat the repository's current documentation convention as the source of truth. Do not create a new knowledge system when one already exists.

## Read Selectively

1. Identify the topic and the decision or behavior it can affect.
2. Locate the nearest relevant documentation, decision record, module context, or knowledge index.
3. Read only the linked material needed for the task.
4. Verify important claims against current code, configuration, or authoritative external documentation.
5. Mark stale or conflicting knowledge instead of silently relying on it.

Historical notes explain intent; current source and live contracts determine present behavior.

## Think Systemically

For a material change, trace:

- Producers and consumers of changed data or interfaces.
- Configuration, deployment, migration, and rollback implications.
- Tests, examples, runbooks, and documentation that encode the old behavior.
- Ownership and trust boundaries affected by the decision.

Stop at unrelated domains or work the user did not authorize.

## Write Only Durable Value

When documentation updates are authorized and needed, record:

- The stable fact, decision, constraint, or integration behavior.
- Evidence or provenance and the date when freshness matters.
- Rationale and trade-offs for decisions.
- Scope, exceptions, and a trigger for revisiting the entry.
- Pointers to detailed local documents instead of duplicating them centrally.

Prefer updating an existing document over creating overlapping notes. Keep module-specific knowledge close to that module when repository conventions support it.

## Lane-Based Operational Snapshots

Maintain cross-thread operational state without reading old chat threads by combining `.agent/knowledge/knowledge_index.md` with independent lane files under `.agent/knowledge/<lane>.md` (for example `ios-testflight.md`, `android-release.md`, `backend-vps.md`):

- Keep a concise **Active Stage & Delivery Policy** section at the top of `.agent/knowledge/knowledge_index.md` recording **Current Delivery Flow** (for example commit only, direct web APK, or Google Play Testing AAB + App Store TestFlight IPA), **Superseded Flows** from earlier threads, and **Next Horizon**; overwrite it in place whenever the project's delivery pipeline or stage shifts.
- Keep each `<lane>.md` under 100 lines with a **Current State Snapshot** section (overwrite superseded versions, Bundle IDs, release commands, ports, or service state in place), optional **Next Actions**, and at most 5 **Recent Changes** bullets.
- Declare key config or release files under YAML frontmatter `sources:` in `<lane>.md` so Git drift checks flag stale snapshots automatically.
- Update only `.agent/knowledge/knowledge_index.md` and the lane affected by a consequential build, release, channel migration, or infrastructure mutation so parallel threads never pollute unrelated lanes.
- When working inside a federated parent workspace (`.ag-workspace/workspace.json`), AG-Kit automatically discovers sibling `peers`, ecosystem `hub` catalogs, and cross-project solved patterns read-only; override automatic links only when needed with frontmatter `peers: [...]`, `exclude_peers: [...]`, or `role: hub` in `knowledge_index.md`, and register reusable technical breakthroughs with `ag-kit federation add-pattern`.
- Record non-obvious architectural rationale in `.agent/decisions/` only when trade-offs cannot be inferred from source code.

## Memory Tiers

Organize knowledge by durability:

- Working context: the active conversation window. Keep it focused on the current task; avoid approaching capacity during large refactors.
- Session summaries: capture accomplishments, decisions, and next steps at session boundaries or before context compaction. Load selectively at the next session, not everything.
- Cross-session patterns: debugging strategies, project conventions, and recurring fixes extracted from successful sessions. Extraction happens at session end, not during active work.
- Durable knowledge: architecture decisions, API contracts, deployment topology. Stored in project documentation, referenced by agents but not owned by them.

Current source and the working tree remain authoritative over any stored tier.

## Context Budget

- Keep active tool and MCP counts bounded; performance degrades as tool schemas consume context.
- Summarize large outputs instead of flooding the working context.
- Read only instructions and knowledge relevant to the active task.
- Context compaction shortens conversation history; it does not replace project knowledge retrieval.

## Optional Capability Usage

Use AG-Kit MCP tools when the host exposes them. A tool name in this document is descriptive, not proof that the capability is installed. If MCP is unavailable, use repository files and current source directly, and skip optional telemetry or memory mutations:

- Use `ag_kit_context` to retrieve bounded project context without flooding the working window.
- Use `ag_kit_memory_candidate` to stage verified facts as durable knowledge after confirmation.
- Use `ag_kit_memory_apply` only after explicit user approval to persist candidates.
- Use `ag_kit_memory_status` to check whether the knowledge index is fresh before relying on stored context.
- Use `ag_kit_plan` at the start of a task or phase when project history materially affects the work, not every turn. If unavailable, use the AG-Kit CLI when installed or perform bounded retrieval directly.

## Exclude

- Credentials, tokens, personal data, and private transcripts.
- Raw logs, temporary hypotheses, and one-off command output.
- Code snippets that will become stale when a source link is sufficient.
- External claims that have not been verified.

For audits, reviews, or explanations, report recommended knowledge changes without writing them unless the user asks for edits.
