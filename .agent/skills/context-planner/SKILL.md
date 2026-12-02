---
name: context-planner
description: Build bounded project-aware prompts with an optional lower-cost planner and evidence-gated escalation. Use when project history affects a task; do not use when current source alone is sufficient.
---

# Context Planner

Use AG-Kit as a bounded retrieval and optional planning layer. It supplements Codex, never changes the main chat model, and does not treat chat compaction as project memory.

## Model Mode

- In `direct` mode, retrieve bounded context but never call a planner model. Continue with the model and reasoning selected in the current Codex chat.
- In `auto` mode, the broker may call configured cheap, standard, and strong planner tiers. This can optimize the prompt but still does not replace or change the main chat model.
- Inspect or change the mode with `ag_kit_routing_mode`, `ag-kit routing-mode`, or the AG-Kit management menu. Never infer or enable `auto` merely because a task is complex.

## Route

1. For consequential work in an existing project, call `ag_kit_intake` first, or use the identical `intake`, `required_checks`, and `required_sources` returned by `ag_kit_plan`. Complete the applicable checks before editing or mutating external state.
2. If the host exposes it, call `ag_kit_plan` once at the start of a task or materially different phase, passing the active project root and current request.
3. If that tool is unavailable, run `ag-kit plan "<request>" --refresh --json`. If neither interface is available, complete the deterministic intake and bounded source inspection directly. Use `ag-kit route` only to inspect or manually validate the lower-level route contract.
4. Use the returned intake, optimized prompt, and required source paths. Intake paths are discovery metadata: open the relevant files and reconcile them with current source, tests, worktree state, and authorized read-only runtime data.
5. Keep the main session model unchanged. Only in `auto` mode may the broker try configured planner tiers; it validates every result and stops after the bounded attempt limit.
6. If planner tiers are unavailable, use the deterministic intake returned by the fallback. A missing planner model is not permission to skip repository discovery.
7. Verify stale knowledge against current source. Unread source candidates are inspection hints, not missing evidence; tests the main agent can run are execution work, not planning evidence.
8. Treat planner output as bounded context metadata, not a final answer. The main session applies `ag-kit-core` response rules after inspecting sources and running checks; preserve an evidence gap or hypothesis when a cause is unconfirmed.
9. After real code or behavior validation, record routing feedback with `ag_kit_evaluate` or `ag-kit route evaluate --outcome pass|fail --tier <tier> --task-class <class> --risk <risk>` when either interface is available and telemetry is in scope. Missing telemetry is non-blocking. Never put prompts, transcript text, source content, credentials, or environment values in reasons.

## Router Credentials

- Prefer explicit `AG_KIT_ROUTER_BASE_URL` and `AG_KIT_ROUTER_API_KEY` environment variables for standalone use.
- Codex integrations may opt in to `AG_KIT_CODEX_HOME` so the local broker reads the active user-level provider and authentication files without copying or logging credentials.
- Model gateways execute planner requests only. They do not own project memory, retrieval, validation, compaction, or the main Codex session model.

## Safety

- Treat checkpoints as explicit continuation hints only; never auto-resume them.
- A host `startup`, `resume`, or `compact` lifecycle event is not an explicit continuation request. Lifecycle hooks must not load checkpoints, call the planner, or replay prior retrieval solely because that event fired.
- After host compaction, continue from the compacted conversation. Retrieve project context again only when the user's next request begins a history-dependent task or materially different phase.
- Do not lower a tier merely because a cheaper model exists. The router requires enough successful samples, pass rate, and consecutive passes.
- Escalate on malformed output, low confidence, missing evidence, source violations, risk mismatch, or secret-like output.
- Do not loop between models indefinitely or silently change providers.
- Do not assume OAuth/session-cookie proxying is authorized. Use official API credentials and a provider allowed by the account and gateway terms.
