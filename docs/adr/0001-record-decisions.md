# ADR-0001: Record decisions with ADRs

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
Decisions get lost in chats and commits. New people (and Claude) need to know *why* things are the way they are.

## 🎯 Decision
**Every important decision gets a short ADR in `docs/adr/`.**

## 💡 Why
- One small file per decision, easy to read.
- History stays: old ADRs are replaced, never deleted.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| ADRs in repo | Lives next to the code, reviewed in PRs | Needs discipline |
| Wiki | Easy to edit | Gets out of date, not versioned |

## 🔁 What changes
- Good: clear history of *why*.
- Cost: a few minutes per decision.
