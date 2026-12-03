# AG-Kit Runtime Rules

Load this file only when repository-wide AG-Kit behavior is relevant.

## Instruction Boundaries

- Higher-priority platform, user, and more specific repository instructions win.
- AG-Kit skills and profiles add domain knowledge; they do not replace the host agent's safety, approval, planning, or tool rules.
- Treat named tools, skills, subagents, hooks, telemetry, and git operations as optional capabilities. Use them only when the host exposes them and policy permits them; otherwise use a safe host-native or local fallback.
- Examples describe reusable patterns. Do not hard-code an example's filenames, framework, provider, or failure mode into unrelated work.

## Skill Selection

1. Match the task against concise skill descriptions in the host's discovered skill list or `.agent/skills_registry.json`.
2. Activate the smallest set that covers the work.
3. Read each selected `SKILL.md` completely.
4. Load only the references, scripts, or assets required for the current variant.
5. Stop using a skill when the task leaves its domain.

Do not read every skill, force a persona, or route work solely from a keyword.

## Project Knowledge

- Current source is authoritative for present behavior.
- Curated knowledge under `.agent/knowledge/` records intent, constraints, decisions, the project's **Active Stage & Delivery Policy** at the top of `.agent/knowledge/knowledge_index.md`, and lane-isolated operational snapshots (`<lane>.md` < 100 lines).
- Overwrite the affected `<lane>.md` snapshot and `Active Stage & Delivery Policy` in `knowledge_index.md` after consequential builds, releases, store-channel transitions, Bundle ID changes, or infrastructure mutations (marking superseded flows explicitly).
- Checkpoints under `.agent/checkpoints/` are explicit continuation aids, not automatic startup state.
- Generated indexes under `.agent/generated/` or `.agent/brain/` are rebuildable and non-canonical.
- Never store secrets, environment values, raw transcripts, or unverified guesses as durable knowledge.

## Continuity

When resuming work, start with the latest user request and current worktree. Use a checkpoint only when explicitly selected, verify its repository and freshness, and prefer current evidence when it conflicts with stored context.

## Consequential Existing-Project Work

Before editing, deploying, migrating, or mutating an external system, follow `.agent/rules/project-intake.md`. Planner failure never waives its deterministic evidence checks.

## Make Results Easy to Act On

- Lead with the answer, result, or next action; use bounded steps for multi-step work.
- Make completed, blocked or failed, and next state explicit so the reader does not reconstruct state from prior turns.
- Separate evidence from inference and unknowns; state a hypothesis and the next diagnostic when a cause is unconfirmed.
- Honor explicit output formats and depth requests, and omit unnecessary preambles, tangents, and generic closers.
