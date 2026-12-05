# ADR-0008: Fake sensor data for heavy load

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
A main goal is to prove the system handles a heavy load of very precise sensor data. We don't have many real sensors.

## 🎯 Decision
**Build a sensor simulator that sends fake data shaped like real samples, at any rate we choose.**

## 💡 Why
- We can test any load.
- Real sample data keeps the fake data realistic.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Simulator + real samples | Any load, realistic | Must build simulator |
| Real sensors only | Real | Too few, no heavy load |

## 🔁 What changes
- Good: load tests on demand.
- Cost: simulator is one more part to keep.
