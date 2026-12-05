# 📐 Specs

We write the spec **before** the code.

## 🔁 Flow
1. Idea
2. HTML prototype (`prototype/`)
3. `spec.md` — what + why
4. `plan.md` — how
5. `tasks.md` — small steps
6. 1 task = 1 PR → review → merge

## 📁 One folder per feature
```
specs/001-short-name/
├── spec.md    what + why (user view)
├── plan.md    how (API, UI, data, tests)
└── tasks.md   small steps, 1 task = 1 PR
```
Start: copy `_template/` to `specs/NNN-short-name/`.

## ✅ Rules
- No code without an approved `spec.md`.
- Each PR links its task: `specs/NNN-name/tasks.md#task-N`.
- Spec changes? Update the spec first, then the code.
