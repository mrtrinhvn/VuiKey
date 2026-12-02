# AG-Kit Runtime Architecture

AG-Kit is a portable, file-based capability layer for coding agents. Its design favors one canonical source, progressive disclosure, explicit lifecycle actions, and project evidence over remembered assumptions.

## Runtime Layout

```text
.agent/
  skills/              Canonical progressive-disclosure capabilities
  agents/              Optional capability profiles
  rules/               Scoped project guidance
  workflows/           Optional task wrappers
  knowledge/           Curated, sourced project knowledge
  checkpoints/         Explicit continuation hints
  generated/           Rebuildable indexes and reports
  brain/               Rebuildable analysis artifacts
  cache/               Disposable derived state
  decisions/           Durable project decisions
  skills_registry.json Derived discovery metadata
.agents/
  skills/              Interoperable view of canonical skills
```

Project-specific adapters may exist outside these paths, but they should point to canonical guidance and preserve user-owned content.

## Capability Layers

### Skills

Skills are the primary portable capability. Discovery begins with concise `name` and `description` metadata. Load a skill body only when its trigger matches the task, then read references or run scripts only when its instructions require them.

### Profiles

Files under `.agent/agents/` provide optional domain focus. A profile may select a small set of installed skills, but it must not assume a particular runtime, framework, or delegation ritual. Native agent behavior remains available.

### Rules and Workflows

Rules constrain a known project scope. Workflows are optional wrappers for recurring tasks. Neither layer should duplicate a skill body or turn conditional guidance into a universal gate.

## Information Planes

1. Current code, configuration, tests, schemas, and contracts are authoritative for present behavior.
2. `.agent/knowledge/` contains curated Markdown with scope, provenance, and freshness expectations.
3. `.agent/checkpoints/` contains explicitly created continuation hints and never auto-resumes work.
4. `.agent/generated/`, `.agent/brain/`, and `.agent/cache/` contain derived data that can be rebuilt and is never canonical.

Information moves between planes only through an explicit, reviewable action. Secrets, raw transcripts, environment values, and incidental logs do not become memory by default.

## Portability

`.agent/` is the source of truth. `.agents/skills/` is a compatibility view for agents that discover repository skills there. Other adapters should be thin, non-destructive pointers or synchronized views rather than divergent copies.

Skill and profile metadata should be English, concise, ASCII-safe, and concrete about both use and non-use boundaries. Domain detail belongs in progressively loaded bodies or references.

## Lifecycle Safety

- Initialization creates managed structures without replacing unrelated project content.
- Updates synchronize managed assets while preserving custom skills, profiles, knowledge, and content outside managed blocks.
- Adaptation creates only selected or detected compatibility views and does not silently change global configuration.
- Network indexing, hooks, global registration, knowledge migration, deletion, and checkpoint resume are opt-in.
- Derived registries and indexes are transactional or rebuildable; they do not outrank source files.

## Verification

Verify changes in proportion to their impact. Check metadata and links for documentation changes, run focused behavior tests for implementation changes, and broaden validation when lifecycle or compatibility surfaces are affected. Record what actually ran and any residual risk.
