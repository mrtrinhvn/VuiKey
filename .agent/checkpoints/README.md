# Session Checkpoints

Checkpoints are optional handoff notes for long-running work. Create one only when the user asks, a task needs transfer to another agent or session, or repository policy explicitly requires it.

A useful checkpoint contains:

- Repository identity and timestamp.
- Active objective, scope, and user constraints.
- Completed work with verification evidence.
- Remaining work, blockers, and exact next actions.
- Decisions and failed approaches worth preserving.
- Modified files and uncommitted work that must not be overwritten.

On resume, read the latest user request first, compare the checkpoint with the current worktree, and discard stale claims. Never resume a checkpoint implicitly merely because the file exists.

Do not store secrets, raw transcripts, or large command output here. Durable project facts belong in `.agent/knowledge/`; rebuildable output belongs in `.agent/generated/` or `.agent/brain/`.
