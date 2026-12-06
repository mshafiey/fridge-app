# ADR-0015: Plain SQL migrations run by the worker

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
The database schema changes over time and must be the same everywhere.

## 🎯 Decision
**Numbered SQL files in db/migrations/, applied by `worker migrate` (an init step in the cluster).**

## 💡 Why
- SQL is what TimescaleDB docs use; no tool hides it.
- No extra dependency.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Plain SQL + small runner | Simple, clear | We write the runner (small) |
| Alembic | Python standard | Extra tool, models we don't need |
| dbmate / Flyway | Ready runner | One more image or binary |

## 🔁 What changes
- Good: easy to read and review.
- Cost: no automatic rollback; write a fix-forward migration.
