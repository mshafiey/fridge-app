# ADR-0018: Docs in code: pattern tags, two doc sets, history in git

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-06 | Project owner |

## 📌 Context
We want every part of the code tied to a design pattern and to the task that asked for it.
People need short docs; AI agents need full detail. Change history must not clutter the code.

## 🎯 Decision
**Each main code block has one tag comment (pattern · task · doc link). Docs live in `docs/dev/` (short, for people) and `docs/ai/` (full, for AI). Change and removal history lives in git, specs and ADRs, not in code.**

## 💡 Why
- One line in code is enough to find the pattern, the task and the longer reason.
- Two doc sets: people read fast, AI gets every detail.
- "Updated in plan 2" lines and tombstone comments go stale; git already keeps that history.

## 📏 Rules
- Tag, max 1–2 lines: `// pattern: Idempotent receiver · 001/T3 · docs/dev/patterns.md#idempotent-receiver` (`#` in Python and SQL).
- `docs/dev/`: max 2–3 short paragraphs per topic, mermaid charts (C4 levels 1–3).
- `docs/ai/`: full detail; may be long.
- Every commit names its task (e.g. `001/T3: ...`), so `git blame` shows why a line changed.
- Removed code: note it in the spec, plan or ADR, never as a code comment.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Tag + git history | Short code, history always correct | Need git to see history |
| "Added/updated/removed in plan N" lines in code | History visible in the file | Piles up, goes stale |
| No tags | Less to write | Hard to link code to patterns and tasks |

## 🔁 What changes
- Good: code links to its reason; docs stay small for people.
- Cost: one tag per block and keeping `docs/dev/` and `docs/ai/` up to date.
