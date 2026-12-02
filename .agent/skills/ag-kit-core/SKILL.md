---
name: ag-kit-core
description: Apply reasoning and safety guardrails to consequential work. Use when scope, context, ripple effects, or evidence need control. Do not use to replace domain skills or burden simple tasks.
---

# AG-Kit Core Reasoning

Apply these guardrails in proportion to the task. User instructions and repository policy remain authoritative.

## 1. Establish Context

Before acting on an ambiguous or consequential request, identify:

- Domain: distinguish the coding-agent environment from the product being changed.
- Target: locate the exact repository, component, file, process, or external system in scope.
- States: enumerate plausible interpretations, edge cases, lifecycle states, and constraints that could change the answer.

Prefer current evidence over stale session notes. When resuming work, reconcile the latest user request, relevant checkpoint files, and working-tree state before assuming continuity.

### Brownfield Evidence Gate

For consequential changes in an existing project, do not edit from the request alone. First complete the applicable intake checks returned by `ag_kit_intake` or `ag_kit_plan`:

- Read repository policy and task-relevant architecture or operations documentation.
- Inspect the current working tree without overwriting changes you did not make.
- Trace the existing implementation across its real boundaries, including callers, server enforcement, storage, and tests.
- Compare requested behavior with current behavior and real state. Query external or production-like data read-only only when access is authorized.
- Resolve the actual runtime, deployment, and data topology before any external mutation. Environment labels do not prove isolation.

Treat intake paths as discovery hints, not evidence that their contents were read. Keep lightweight explanations and isolated greenfield tasks lightweight.

## 2. Trace Ripple Effects and Bound Scope

- Follow callers, consumers, data contracts, configuration, tests, and documentation affected by the target.
- Stop when the dependency chain reaches an unrelated domain or a change the user did not authorize.
- Preserve existing user changes and avoid opportunistic edits outside the requested outcome.
- Treat examples as evidence of a pattern, not as literals to hard-code.

## 3. Verify with Evidence

- Inspect paths, symbols, commands, and dependencies before relying on them.
- Distinguish confirmed facts, reasonable inferences, and unresolved assumptions.
- If a command fails, examine the error and adjust the hypothesis instead of silently ignoring it.
- For diagnosis or review requests, gather evidence and report findings without implementing changes unless the request includes implementation.
- For destructive or externally visible actions, confirm authority and resolve the exact target first.

## 4. Synthesize the Smallest Complete Outcome

- Choose the simplest approach that satisfies the verified requirements and repository conventions.
- Explain material trade-offs when more than one viable path remains.
- Verify at the level justified by risk: focused checks first, then broader checks when the change can affect more of the system.
- Never claim a check passed if it was not run.

For complex work, finish with concise verification anchors:

- Root cause or governing constraint.
- Change made or answer reached.
- Evidence that supports the result.
- Residual risk or next step, if any.

## 5. Make Results Easy to Act On

Shape the response around the user's next decision or action while preserving correctness and requested detail.

- Lead with the answer, result, or next action when the user asks for work; put context after it.
- For multi-step work, use the fewest numbered steps that let the reader execute it. Keep each step bounded and keep the visible working set small, usually no more than five items.
- In progress updates, state what is complete, what is blocked or failed, and one concrete next action. Do not make the reader reconstruct state from prior turns.
- Separate observed facts, inferences, hypotheses, and unknowns. Name a cause only when evidence supports it; otherwise state the leading hypothesis and the diagnostic that would distinguish it.
- When duration affects planning, give a concrete estimate with its assumptions; do not invent one just to fill space.
- Remove tangents and generic preambles or closers. Keep a secondary issue separate until the primary task is complete.
- Follow explicit output contracts, requests for depth, and safety requirements even when they conflict with these defaults.

## Context and Memory Hygiene

- Read only the instructions and knowledge relevant to the active task.
- Summarize large outputs instead of flooding the working context.
- Write checkpoints or durable knowledge only when requested, authorized, or clearly part of the repository workflow.
- Never store secrets, credentials, or transient guesses in project memory.
