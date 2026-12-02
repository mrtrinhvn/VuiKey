# Code Change Workflow

Apply this workflow in proportion to the change.

## 1. Establish the Contract

- Identify the requested outcome, current behavior, constraints, and observable success criteria.
- Inspect repository instructions, relevant code, callers, tests, and configuration before editing.
- For consequential work in an existing project, follow `.agent/rules/project-intake.md` and complete the applicable intake checks before editing or external mutation.
- Ask a question only when an undiscoverable choice would materially change the implementation.

## 2. Choose the Smallest Complete Change

- Prefer repository conventions and existing abstractions.
- Preserve unrelated edits and avoid opportunistic rewrites.
- Trace compatibility, migration, security, and rollback implications when the boundary is consequential.
- Use a written plan for multi-step work; keep obvious changes direct.

## 3. Implement Safely

- Use the host's available file and shell capabilities rather than product-specific tool names.
- Read a file before modifying its existing content.
- Keep generated output, vendored files, and lockfiles tied to the command that owns them.
- Do not install dependencies, run networked setup, or modify production state unless the task authorizes it.

## 4. Verify and Report

1. Run the narrowest check that proves the changed behavior.
2. Add relevant regression coverage.
3. Run broader lint, type, build, integration, or smoke checks according to blast radius.
4. Inspect the final diff for unintended files and whitespace errors.
5. Report checks that passed, failed, or were not run without overstating evidence.
