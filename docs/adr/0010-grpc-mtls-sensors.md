# ADR-0010: Sensors talk to ingest over gRPC + mTLS

| Status | Date | Deciders |
|:--|:--|:--|
| ♻️ Replaced by [ADR-0012](0012-mqtt-mtls-sensors.md) | 2026-12-05 | Project owner |

## 📌 Context
Sensors must stay connected and the link must be fast and very secure.

## 🎯 Decision
**Sensors stream data to the Go ingest service with gRPC over mutual TLS (one certificate per sensor).**

## 💡 Why
- One long-lived stream per sensor: fast, low overhead.
- mTLS: only sensors with a valid certificate can connect.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| gRPC + mTLS | Fast, typed, no extra broker | Needs certificate management |
| MQTT + broker | IoT standard | Extra broker to run |
| HTTPS POST | Simple | New request per message, slower |

## 🔁 What changes
- Good: secure and fast by default.
- Cost: we must issue and rotate sensor certificates.
