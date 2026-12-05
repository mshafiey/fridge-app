# ADR-0006: Local checks first, free GitHub Actions second

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
We want fast feedback and no cost.

## 🎯 Decision
**Run `make check` locally. Free GitHub Actions run the same checks on every PR.**

## 💡 Why
- Local is fastest.
- Actions are free for public repos.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Local + free Actions | Fast, free | Keep both in sync |
| Local only | Simple | No PR check |

## 🔁 What changes
- Good: every PR checked.
- Cost: none.
