# Project Decisions

Use the repository's existing decision-record convention when one exists. Otherwise, store durable decisions as small Markdown records under `.agent/knowledge/` or append structured events to `decisions.jsonl` only when the user or project workflow requests it.

Each decision should include the decision, rationale, scope, provenance, date, status, and any superseded decision. Prefer append-only supersession over rewriting historical entries.

Do not log routine implementation details, guesses, secrets, transcripts, or command output. AG-Kit lifecycle commands preserve this directory and never create decisions automatically.
