---
name: context
description: Retrieve a bounded project context bundle for the current task or phase. Use when project history materially affects the work; do not replay the full chat or knowledge tree.
---

# Retrieve Bounded Context

$ARGUMENTS

1. For consequential work in an existing project, call `ag_kit_intake` or use the intake embedded in `ag_kit_plan`. Complete its applicable checks before editing, deploying, or mutating external state.
2. In Codex, call `ag_kit_plan` once when project history affects a task or materially different phase. Use its intake, optimized prompt, and required source paths rather than replaying the full chat.
3. If MCP is unavailable, run `ag-kit plan "<request>" --refresh --json`. The fallback still returns deterministic intake checks. Use `ag_kit_context` or `ag-kit context "<request>" --refresh` only when bounded retrieval is needed without model planning.
4. Current code, configuration, tests, schemas, worktree state, authorized read-only runtime data, and the latest user request remain authoritative. Intake paths are discovery hints, not proof that a source was read.
5. Do not append the same bundle on every turn. Retrieve again only when focus changes or the source revision makes the bundle stale.
6. Before `/compact` or `/new`, save `ag-kit checkpoint save active --stdin` only when an explicit continuation needs unresolved state, decisions, changed files, and next verification steps.
7. Resume by passing checkpoint `active` to `ag_kit_plan`, or use `ag-kit plan "<request>" --checkpoint active --json`, only when the user explicitly continues that handoff.
8. Treat compact as chat-history compression. It does not select project knowledge and does not replace retrieval, routing, durable memory, or checkpoints.

Never store transcripts, raw prompts, secrets, credentials, or unrelated repository content in knowledge or checkpoints.
