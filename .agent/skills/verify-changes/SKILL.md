---
name: verify-changes
description: Prove code or config changes with execution and evidence. Use after implementation, refactoring, or fixes; do not use inspection alone or run unapproved production checks.
---

# Verify Changes with Evidence

Verification should test the behavior that changed, then expand according to blast radius.

## Build a Verification Map

Identify:

- The original requirement or failure.
- Files and contracts changed.
- Direct behavior expected now.
- Neighboring behavior that could regress.
- Checks available in the repository.

## Select Checks

- Bug fix: reproduce the original failure and show that the same scenario now passes.
- New behavior: exercise the public interface with representative and invalid inputs.
- Refactor: run focused existing tests plus compile or type checks that cover changed boundaries.
- API or data contract: validate producer and consumer behavior, including error responses and migration compatibility.
- UI: render the affected states and inspect interaction, accessibility, responsiveness, and console errors when tooling is available.
- Build or configuration: load or start the affected component in the appropriate non-production environment.

Prefer repository scripts and documented workflows. Inspect commands before running them; do not invent package scripts or install missing tools without authorization.

## Execution Order

1. Run the narrowest check that directly proves the change.
2. Fix or report failures before broadening the suite.
3. Run broader lint, type, build, integration, or end-to-end checks when the change can affect those surfaces.
4. Inspect the working tree for unintended generated or modified files.
5. Stop background processes started for verification.

## Report

State:

- What was verified.
- Exact checks run and their important results.
- Evidence connecting the result to the requirement.
- Checks that could not be run and why.
- Residual risks or manual steps still needed.

Never convert a failed or skipped check into a passing summary. A clean static check does not prove runtime behavior unless the requirement is itself static.

## Verification Gates

Apply verification at relevant transition points, scaled to the changed behavior, repository policy, requested operation, and risk:

- Pre-commit: when a commit is authorized, run the narrowest lint and focused tests that cover the changed files. Report failures and do not present the commit as verified.
- Pre-push: when a push is authorized, run the repository's relevant broader tests and type checks; use the full suite only when policy or blast radius warrants it. Check changed content for secrets and unintended debug markers.
- Pre-deploy: before an authorized deployment, run the repository's deployment and security checks for the affected surface. Use `api-security-best-practices` only when that skill is installed; otherwise follow current repository security policy.
- Post-test: extract reusable learnings only when they are durable and writing knowledge is in scope. Use `ag_kit_memory_candidate` only when the tool is available.

If a relevant check cannot run, report why and the residual risk. Verification guidance never grants permission to commit, push, deploy, install tools, or mutate external state.

## Persisting Verification Evidence

When verification produces reusable facts, stage them with `ag_kit_memory_candidate` only if the tool is available and durable knowledge writes are authorized. Record routing feedback with `ag_kit_evaluate` when available. Missing MCP tools are a graceful no-op: retain the evidence in the task report and continue.
