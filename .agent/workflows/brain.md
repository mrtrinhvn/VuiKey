---
name: brain
description: Build a local, rebuildable project summary and knowledge inventory. Use when the user asks to refresh project context; do not treat generated output as durable truth.
---

# Refresh Project Context

$ARGUMENTS

1. Confirm the repository root and inspect current code, configuration, tests, and package metadata.
2. Do not read secret values. If environment files matter, inspect key names only and avoid printing them.
3. Run `ag-kit brain` when the local CLI is available, or create the equivalent derived summary with host-native tools.
4. Keep output under `.agent/generated/` or `.agent/brain/`.
5. Preserve every file under `.agent/knowledge/` and `.agent/checkpoints/`.
6. Report the generated paths, source coverage, broken links, and any unverified areas.

Do not install an indexer, call an external service, create a Git hook, register the project globally, or update curated knowledge unless the user separately requests it.
