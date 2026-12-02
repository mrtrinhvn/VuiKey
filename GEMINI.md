# AG-Kit Project Guidance

AG-Kit adds portable, repository-local guidance. System instructions, the current user request, and more specific project rules take precedence.

## Work from Current Evidence

- Treat current code, configuration, tests, schemas, and live contracts as authoritative.
- Inspect the working tree before editing and preserve unrelated or user-authored changes.
- Use host-native file, search, shell, planning, and delegation capabilities. Do not depend on a literal tool name from another agent product.
- Treat named tools, skills, subagents, hooks, telemetry, and git operations as optional capabilities. A name in guidance does not prove that the capability is installed, callable, permitted, or appropriate; use a safe local fallback when it is not.

## Load Expertise Lazily

- `.agent/` is the canonical AG-Kit runtime.
- `.agents/skills/` is the interoperable skill view used by supported agents.
- Select a skill only when its `description` matches the active task.
- Read that skill's `SKILL.md`, then load references or run scripts only when the instructions require them.
- Treat skills as supplemental expertise, not as permission to override repository policy or expand task scope.

## Use Memory Carefully

- Read `.agent/knowledge/knowledge_index.md` only when prior project decisions or constraints could affect the task.
- Keep operational state isolated by lane in `.agent/knowledge/<lane>.md` (< 100 lines current snapshot + up to 5 recent changes, routed via `.agent/knowledge/knowledge_index.md`); update the affected lane after consequential builds, releases, or infrastructure changes.
- Treat `.agent/checkpoints/` as opt-in handoff notes. Resume one only when the user or workflow explicitly selects it.
- Treat `.agent/generated/`, `.agent/brain/`, and `.agent/cache/` as rebuildable indexes, never as canonical truth.
- Verify stale or consequential memory against current source before acting.

## Execute Proportionally

- For consequential work in an existing project, read `.agent/rules/project-intake.md` and complete its applicable checks before editing or external mutation.
- Ask only about choices that materially change the result; otherwise make a bounded, evidence-backed assumption and proceed.
- Plan multi-step or high-risk work, but avoid process overhead for obvious changes.
- Trace affected callers, consumers, configuration, tests, and documentation without drifting into unrelated work.
- Do not automatically install dependencies, hooks, indexers, register projects globally, create checkpoints, or write durable memory.
- Verify the changed behavior first, then broaden to relevant tests, lint, type, build, or smoke checks.

## Make Results Easy to Act On

- Lead with the answer, result, or next action; put context after it.
- Use the fewest bounded steps that let the reader act, and make completed, blocked or failed, and next state explicit.
- Separate evidence from inference and unknowns; state a hypothesis and the next diagnostic when a cause is unconfirmed.
- Honor explicit output formats and depth requests, and omit unnecessary preambles, tangents, and generic closers.

For deeper guidance, load the relevant file under `.agent/rules/` or the matching skill. Do not load the entire runtime at session start.
