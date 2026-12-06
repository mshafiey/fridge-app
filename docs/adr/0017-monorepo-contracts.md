# ADR-0017: One repo, separate services, JSON Schema contracts

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
Services are in Go and Python. They must stay separate apps but evolve together.

## 🎯 Decision
**One repo with a folder and image per service. Services share only messages, described as JSON Schema in contracts/. Each side tests against it.**

## 💡 Why
- One PR can change a message and both sides.
- Languages never share code; the schema is the only link.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Monorepo + schemas | Simple, safe changes | Repo grows |
| Repo per service | Full independence | More repos, harder to change together |
| Schema registry | Checks at runtime | One more service to run |

## 🔁 What changes
- Good: contract breaks are caught in tests.
- Cost: keep schemas up to date.
