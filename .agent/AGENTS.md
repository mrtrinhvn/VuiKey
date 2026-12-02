# AG-Kit Runtime Guidance

- Treat `.agent/` as the canonical runtime and `.agents/skills/` as the interoperable skill view.
- Preserve project knowledge, checkpoints, decisions, custom skills, and user-owned adapter text.
- Keep each `SKILL.md` in concise English with only `name` and `description` frontmatter.
- Put activation boundaries in the description and load references or scripts only when needed.
- Treat current source as authoritative; use curated knowledge selectively and generated indexes only as navigation aids.
- When project history matters, prefer one `ag_kit_plan` call at the start of a task or phase if the host exposes it; otherwise use `ag-kit plan`, bounded source inspection, or the deterministic intake as the fallback. Do not append the result again on every turn.
- Treat named tools, skills, delegation, hooks, telemetry, and git operations as optional capabilities, not proof that they are installed, callable, permitted, or appropriate.
- Use `context-planner` for bounded project context. Respect its explicit routing mode: `direct` uses the model selected in the current chat; `auto` may call configured planner tiers.
- Treat route tiers as planner-subagent choices only; routes never change the main session model.
- Treat compact as chat-history compression, not project-knowledge retrieval.
- Save and resume checkpoints only when the user explicitly needs continuity across `/compact` or `/new`.
- Never resume a checkpoint, install a hook or indexer, or write durable memory automatically.
- Follow higher-priority repository instructions and avoid unrelated edits.
