# IDE Adapters

AG-Kit keeps `.agent/` as the canonical runtime and generates small entry files for supported coding agents. Adapter generation is non-destructive: AG-Kit owns only its marked block and preserves user-authored text around it.

## Lifecycle

- `ag-kit init` creates the runtime, the Codex skill bridge, and applicable adapters.
- `ag-kit update` refreshes managed adapter blocks after rules change.
- `ag-kit adapt` detects supported tools or refreshes an explicit selection.

## Mapping

| Tool | Entry file | Detection or selection |
|:--|:--|:--|
| OpenAI Codex | `AGENTS.md` + `.agents/skills` | Repository adapter; request with `--ide codex` |
| OpenCode | `AGENTS.md` + `.agents/skills` | Explicit selection with `--ide opencode` |
| Antigravity | `GEMINI.md` | Native project entry; no generated adapter |
| Cursor | `.cursorrules` | Existing file, `.cursor/`, or supported process detection |
| Claude Code | `CLAUDE.md` | Existing file, `.claude/`, or supported process detection |
| Windsurf | `.windsurfrules` | Existing file or supported process detection |
| Aider | `.aider.conf.yml` | Existing file or supported process detection |
| Continue | `.continue/rules.md` | Existing `.continue/` directory |

```bash
ag-kit adapt
ag-kit adapt --list
ag-kit adapt --ide codex,opencode,cursor,claude-code
```

## State

`.agent/adapters/state.json` records:

- `ag_kit_version`: version that generated the state.
- `detected_ides`: normalized requested or detected adapter IDs.
- `generated_files`: managed adapter files successfully refreshed.
- `skill_bridges`: host-specific skill views successfully refreshed.

OpenCode is not auto-detected because AG-Kit does not assume a stable project marker for it. Do not infer that any tool is installed solely from this state. Adapter files are compatibility views; source rules and skills remain under `.agent/`.

Managed copy refreshes are staged before replacement. If a user-managed bridge contains a divergent same-name skill, AG-Kit preserves it, warns, and omits that bridge from `skill_bridges` instead of claiming canonical compatibility.

Additive pack installation snapshots mutable bridge views, their ownership markers, and preservation archives before refresh. A failed skill copy or metadata publication restores those views and leaves no partial skill directory for a later retry to misclassify as installed.
