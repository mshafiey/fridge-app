# ADR-0004: Use Ponytail for less code

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
We want small, clean code. AI agents tend to write too much.

## 🎯 Decision
**Enable the Ponytail Claude Code plugin in every repo (`.claude/settings.json`).**

## 💡 Why
- Makes Claude write the minimum code needed.
- Keeps security, validation and error handling.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Ponytail | Less code, faster, cheaper | Extra plugin to trust |
| Rules in CLAUDE.md only | No plugin | Weaker effect |

## 🔁 What changes
- Good: smaller diffs, faster reviews.
- Cost: install only from DietrichGebert/ponytail (official).
