# Fridge App

Refrigerator temperature management service. Kubernetes-friendly (container image, health/readiness endpoints, config via env).

## Status
Scaffold only. The user will explain the details in a session opened in this folder; record them here.

## Standalone rule
- This repo is public and must work on its own. Everything needed to build, run and test it lives here.
- Never mention private planning, personal rules or other private material in this repo.
- Talk to sibling projects only through documented interfaces (images, Helm values, APIs, kubeconfig).

## Workflow (fast + reviewed)
1. Small change on a branch.
2. Run tests/lint locally (`make check`).
3. Claude review: `/code-review` and `/security-review`.
4. Codex review (second opinion) before merge.
5. Fix findings, then merge. Ask the user when unsure.

## How to answer
- Short and simple. Plain, everyday English (the user's second language).
- Long topic: split into numbered parts, one short line each. Explain a part only when asked.

## Code and decisions
- Follow `docs/code-style.md` — small, clean, clear.
- Every important decision → new ADR in `docs/adr/` (copy `template.md`).

## How we build
1. Idea
2. HTML prototype (`prototype/`)
3. `spec.md` — what + why
4. `plan.md` — how
5. `tasks.md` — small steps
6. 1 task = 1 PR → review → merge
- Details: `specs/README.md`. Prototype rules: `prototype/README.md`.
- Ponytail plugin is enabled in `.claude/settings.json`: write the minimum code needed.
