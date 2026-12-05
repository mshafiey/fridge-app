# ADR-0005: Secrets in local .env files

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
Tokens and kubeconfig must never reach this public repo.

## 🎯 Decision
**Secrets live in a local `.env` (git-ignored). Commit only `.env.example` with empty values.**

## 💡 Why
- Simple.
- Nothing secret in git.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Local .env | Simple, free | Back up by hand |
| Secret store | Strong | Heavy for now |

## 🔁 What changes
- Good: safe public repo.
- Cost: move to a secret store later.
