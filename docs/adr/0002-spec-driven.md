# ADR-0002: Spec-driven development

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
Big changes are hard to review. Without a plan, code grows messy.

## 🎯 Decision
**Every feature starts with spec.md → plan.md → tasks.md in `specs/`. One task = one PR.**

## 💡 Why
- We agree on *what* before *how*.
- Small PRs are fast and easy to review.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Own simple process | No extra tool, easy | Needs discipline |
| GitHub Spec Kit | More structure | One more tool |
| No specs | Fast start | Messy later |

## 🔁 What changes
- Good: clean history, easy reviews.
- Cost: some writing before coding.
