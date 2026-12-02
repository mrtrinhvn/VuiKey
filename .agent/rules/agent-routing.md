# Optional Agent Routing

Skills are the primary portable capability layer. Use a custom agent profile or subagent only when the host supports it and isolation or parallelism materially improves the task.

## Route by Work Shape

- Keep a simple, tightly coupled change in the current agent.
- Delegate independent research, audits, or verification that can run without shared writes.
- Use a specialist profile when domain constraints are substantial and the required skills are installed.
- Keep dependent implementation steps sequential and assign explicit file ownership when agents share a worktree.

## Delegation Contract

Give a worker:

- A concrete outcome and scope.
- Relevant files or artifacts.
- Constraints and user changes to preserve.
- Whether it may edit or must remain read-only.
- Expected evidence and handoff format.

Use the host's native delegation capability. Never assume a tool named `Agent`, `Task`, `TodoWrite`, or any other vendor-specific command exists.

## Synthesis

The coordinating agent remains responsible for understanding results, resolving conflicts, integrating changes, and running final verification. Do not force a persona announcement or a minimum agent count.
