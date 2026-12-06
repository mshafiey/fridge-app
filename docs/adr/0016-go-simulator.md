# ADR-0016: Simulator written in Go

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
The simulator must act as thousands of sensors and send thousands of readings per second from a weak machine.

## 🎯 Decision
**Write the simulator in Go.**

## 💡 Why
- Goroutines make thousands of MQTT connections cheap.
- Same language and MQTT client as ingest.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Go | Fast, cheap concurrency | — |
| Python | Easy | Slow at thousands of connections |
| k6 / Locust | Load tool ready | MQTT support is weak, no mTLS per sensor |

## 🔁 What changes
- Good: one tool for quick and load tests.
- Cost: one more Go app.
