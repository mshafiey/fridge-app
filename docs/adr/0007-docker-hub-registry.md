# ADR-0007: Images on Docker Hub (free)

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
Users need to pull our container image.

## 🎯 Decision
**Publish the image to Docker Hub (docker.io).**

## 💡 Why
- Free for public images.
- Works everywhere.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Docker Hub | Free, well known | Pull limits |
| GHCR | Next to code | Less known |

## 🔁 What changes
- Good: easy to use.
- Cost: watch pull limits.
