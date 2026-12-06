# 🏛️ Architecture

Fridge App collects temperature and humidity from fridge sensors, stores them, and alerts the right person fast.
It is built as **event-driven microservices**; inside each service we keep a **light ports-and-adapters** shape (ADR-0019).

## 1️⃣ Context: who uses it

```mermaid
flowchart LR
  Sensor[Fridge sensor] -->|readings, MQTT + mTLS| App[Fridge App]
  Staff[Staff / admin] -->|browser, via Cloudflare| App
  App -->|alerts| TG[Telegram]
```

- Sensors send readings. Staff see fridges and get alerts. One deployment per customer.

## 2️⃣ Containers: the running parts

```mermaid
flowchart LR
  S[Sensors] -->|8883, mTLS| B[Mosquitto broker]
  B --> I[Ingest · Go]
  I -->|readings| Q[(Redpanda)]
  I -->|bad| D[(DLQ topic)]
  Q --> W[Worker · Python]
  W --> DB[(Postgres + TimescaleDB)]
  W -->|alerts| TG[Telegram]
  U[Browser] --> CF[Cloudflare + Tunnel] --> UI[Angular UI] --> API[API]
  API --> DB
```

| Part | Job | Talks to |
|:--|:--|:--|
| Mosquitto | Checks sensor certificates, routes MQTT messages | Ingest |
| Ingest (Go) | Checks each reading, puts it on the queue | Redpanda |
| Redpanda | Holds readings in order until the worker reads them | Worker |
| Worker (Python) | Saves readings, runs alerts and background jobs | DB, Telegram |
| DB | Fridges, places, people (tables) + readings (time series) | — |
| UI + API | Screens for staff (later spec) | DB |
| Simulator (Go) | Fake sensors and load tests (dev only) | Mosquitto |

Two doors: sensors connect straight to the broker (ADR-0012); people come in only through Cloudflare.

## 3️⃣ Components: inside one service

```mermaid
flowchart LR
  In[Adapter in<br/>MQTT / Kafka / HTTP] --> Core[Core logic<br/>plain functions]
  Core --> Out[Adapter out<br/>Kafka / DB / Telegram]
```

- **Adapter in:** reads a message or request.
- **Core:** the rules (e.g. "is this reading valid?"). No network or DB code, so it is easy to test.
- **Adapter out:** writes to the queue, DB or Telegram.
- A small service may keep all three in one file. Split only when it grows.

## 🧭 Styles we follow

| Style | Where | Why |
|:--|:--|:--|
| Event-driven microservices | Whole system | Each part scales and fails on its own; bursts wait in the queue |
| Ports and adapters (light) | Inside each service | Rules are tested without network or DB |
| DDD, only the light parts | Names and boundaries | Shared words (fridge, sensor, reading, alert) and clear areas |
| 12-factor | All services | Config from env, stateless, Kubernetes-friendly |

**Areas (bounded contexts):**
1. **Readings:** sensor → stored reading (spec 001).
2. **Fridges:** fridges, places, sensors, safe ranges.
3. **Alerts:** out-of-range and silent sensors, Telegram (next spec).
4. **People and access:** who is responsible, who may log in.

**Not used, on purpose:** full DDD (aggregates, repositories, domain events everywhere), CQRS and event sourcing. The domain is small, and they add code without a clear win yet.

## 🔗 More
- Patterns per part: [patterns.md](patterns.md)
- Decisions: [../adr/](../adr/)
- Feature details: [../../specs/](../../specs/)
