# ADR-0011: Telegram bot for first notifications

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
The responsible person must be told fast when a fridge has a problem. We want the simplest first step.

## 🎯 Decision
**Send alerts with a Telegram bot.**

## 💡 Why
- Free, instant, a few lines of code.
- Easy to add other channels later.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Telegram bot | Free, instant, simple | Users need Telegram |
| Email (SMTP) | Everyone has it | Slower, can land in spam |
| SMS | Works everywhere | Costs money |

## 🔁 What changes
- Good: alerts working on day one.
- Cost: bot token is a secret to manage.
