# Portable Agent Flow

AG-Kit augments an agent's native reasoning and tools. It does not replace higher-priority instructions, grant new authority, or require ceremony for simple work.

## Authority and Evidence

Use the latest applicable source in this order:

1. System, developer, user, and repository instructions.
2. Current code, configuration, tests, schemas, and operational contracts.
3. Curated project knowledge with scope, source, and freshness.
4. Explicit checkpoints as continuation hints only.
5. Derived indexes and caches as rebuildable navigation aids.

When sources disagree, verify against the current project instead of silently merging them.

## Request Path

1. Bound the requested outcome, target, authority, constraints, and likely ripple effects.
2. Discover skill metadata and load the smallest relevant set of skills.
3. Read referenced resources or run bundled scripts only when the selected skill requires them.
4. Use an optional capability profile only when its domain focus materially improves the task.
5. Inspect current evidence, act within scope, and preserve unrelated user changes.
6. Verify behavior in proportion to risk, starting with focused checks.
7. Report the outcome, evidence, compatibility impact, and residual risk.

Skills are the primary portable capability layer. Profiles under `.agent/agents/` are optional lenses; they do not force delegation, runtime assumptions, or fixed workflows.

## Collaboration

Delegate only when workstreams are sufficiently independent or need distinct domain analysis. Define ownership and interfaces, avoid overlapping edits, and synthesize results against current source. There is no minimum worker count and no requirement to delegate a task that is clearer locally.

## Context and Memory

- Keep authoritative project behavior in code, configuration, tests, and contracts.
- Keep curated reusable knowledge under `.agent/knowledge/`.
- Create checkpoints under `.agent/checkpoints/` only when continuity is explicitly useful.
- Keep generated indexes under `.agent/generated/`, `.agent/brain/`, or `.agent/cache/`.
- Never auto-resume a checkpoint or treat derived output as canonical.
- Do not capture transcripts, environment values, logs, or secrets as project memory by default.

## Lifecycle Safety

Initialization, updates, and adapters should preserve custom content and make only their documented managed changes. Network access, hooks, global registration, indexing, migration, deletion, and checkpoint resume remain explicit opt-in actions.

## Portable Discovery

`.agent/` is canonical. `.agent/skills/` stores skills, while `.agents/skills/` provides an interoperable discovery view for agents that support that convention. Agent-specific instruction files should remain thin adapters to canonical content rather than independent copies.
