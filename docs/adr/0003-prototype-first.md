# ADR-0003: HTML prototype first

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
UI, API and data are easier to design when we can see the product.

## 🎯 Decision
**Build a plain HTML prototype in `prototype/` first. Specs, API and UI follow it.**

## 💡 Why
- Cheap to change.
- Everyone sees the same thing.
- API comes from real screens, not guesses.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| HTML prototype | Real look, no build | Throw-away code |
| Figma | Nice design tool | Extra tool, not code |
| No prototype | Faster start | API/UI mismatch later |

## 🔁 What changes
- Good: fewer surprises.
- Cost: a little time before real code.
