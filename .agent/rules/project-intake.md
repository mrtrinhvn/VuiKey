# Project Intake and External Mutation

Apply this rule to consequential work in an existing project. Keep simple explanations and isolated greenfield tasks lightweight.

## Mandatory Intake

1. Resolve the exact repository and effective instructions.
2. Inspect the current worktree and preserve changes you did not make.
3. Call `ag_kit_intake`, use the intake embedded in `ag_kit_plan`, or use `ag-kit plan "<request>" --refresh --json` when MCP is unavailable.
4. Open the applicable returned sources. Paths are discovery metadata, not evidence that their contents were read.
5. Reconcile the request with current code, callers, configuration, tests, schemas, documentation, and authorized read-only runtime data.
6. Record unresolved facts that can change the implementation or blast radius. Do not fill them with assumptions.

Planner failure does not waive this intake. Use the deterministic checks returned by the fallback.

## Existing Behavior

- Trace the real flow across UI, API, server enforcement, storage, jobs, and integrations as applicable.
- Treat examples as instances of a general rule, not special cases to hard-code.
- Inspect existing tests before creating new behavior and add regression coverage at the enforcement boundary.
- Enforce authorization and actor-target hierarchy on the server, not only in presentation logic.

## External Systems and Data

Before deploy, migration, or another external mutation:

1. Verify the exact target, running revision, deployment entrypoint, and operator authority.
2. Resolve runtime topology and every shared database, volume, queue, cache, object store, and external API.
3. Inspect real state read-only when authorized. Never expose credentials or copy production data without authorization.
4. Capture a restorable backup and distinguish application rollback from data rollback.
5. Validate migrations or stateful changes on an isolated representative copy before shared data.
6. Define health signals and smoke checks, then verify the target after mutation.

An environment or branch named staging does not prove that data or state is isolated.

## Completion Gate

Do not claim completion until applicable intake checks, focused behavior checks, broader risk-based validation, and final diff inspection have been performed and reported accurately. When a consequential build, release, Bundle ID, or infrastructure state changes, update the matching lane snapshot in `.agent/knowledge/<lane>.md` and `.agent/knowledge/knowledge_index.md` without storing secrets or raw logs.

