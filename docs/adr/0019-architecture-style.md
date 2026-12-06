# ADR-0019: Event-driven microservices, light ports and adapters inside

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-06 | Project owner |

## 📌 Context
We need one clear architecture style for the whole app and one shape for the code inside each service.
The domain is small (fridges, sensors, readings, alerts), but the load can be high.

## 🎯 Decision
**The system is event-driven microservices linked by a queue. Inside each service: adapter in → core logic → adapter out. From DDD we take only shared names and clear areas.**

## 💡 Why
- Queue between services: bursts wait, each part scales and fails on its own.
- Core logic without network or DB: fast, simple unit tests.
- Light DDD: everyone uses the same words; areas stay separate.
- Full DDD, CQRS and event sourcing add much code for a small domain.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Microservices + light ports and adapters | Scales, testable, little code | More parts to run than one app |
| Modular monolith | One app, simple to run | Can't scale ingest and worker separately under load |
| Full DDD + CQRS + event sourcing | Very flexible | Much code and learning for a small domain |

## 🔁 What changes
- Good: clear map for every new feature (which area, which service, which layer).
- Cost: more services to deploy and watch.
