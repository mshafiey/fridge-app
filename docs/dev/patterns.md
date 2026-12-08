# 🧩 Design patterns

Which pattern we use, where, and why. Code points here with a tag (ADR-0018):

```go
// pattern: Idempotent receiver · 001/T3 · docs/dev/patterns.md#idempotent-receiver
```

Find every use of a pattern in code: `grep -rn "pattern: <name>" .`

## 🗺️ Where they sit

```mermaid
flowchart LR
  S[Sensor] -->|MQTT + mTLS| B[Mosquitto]
  B --> I[Ingest]
  I -->|good| Q[(Redpanda)]
  I -->|bad| D[(DLQ)]
  Q --> W[Worker]
  W --> DB[(TimescaleDB)]
  W -->|bad| D
  UI[Angular UI] --> API[API]
  API --> DB
```

| Pattern | Part | Why |
|:--|:--|:--|
| [Competing consumers](#competing-consumers) | Ingest, worker | More copies share the load |
| [Queue-based load leveling](#queue-based-load-leveling) | Redpanda | Bursts wait; the DB is not flooded |
| [Save-then-confirm](#save-then-confirm) | Ingest, worker | Nothing is lost |
| [Dead-letter channel](#dead-letter-channel) | Ingest, worker | Bad messages are kept aside |
| [Idempotent receiver](#idempotent-receiver) | Worker | Same reading twice = one row |
| [Batch insert](#batch-insert) | Worker | Fewer DB round trips |
| [Cache-aside](#cache-aside) | Worker | Fast sensor lookups |
| [mTLS + topic ACL](#mtls--topic-acl) | Mosquitto | Only real sensors, each on its own topic |
| [Contract-first](#contract-first) | All services | Services agree on messages first |
| [Versioned migrations](#versioned-migrations) | Worker, DB | Same schema everywhere, applied once |
| [Health endpoints](#health-endpoints) | All services | Kubernetes can check them |
| [Config from env](#config-from-env) | All services | Same image for every customer |
| [Container / presentational components](#container--presentational-components) | UI | Planned (UI spec) |
| [Service with dependency injection](#service-with-dependency-injection) | UI | Planned (UI spec) |

## Backend

### Competing consumers
Several copies of a service read the same stream and split the messages. Ingest uses an MQTT shared subscription; the worker uses a Kafka consumer group.
- Used in: `ingest/mqtt.go` shared subscription (001/T3); `worker/worker/consume.py` `run`, group `<prefix>.worker` (001/T4)

### Queue-based load leveling
A queue sits between fast senders and a slower reader. Bursts wait in Redpanda, and the worker saves at its own speed.
- Used in: topic `<prefix>.readings` (001)

### Save-then-confirm
Confirm a message only after the next step has it safely (at-least-once). Ingest acks MQTT after Redpanda confirms; the worker commits offsets after the DB commit.
- Used in: `ingest/mqtt.go` `onReading` (001/T3); `worker/worker/consume.py` `run` commits after DB + DLQ (001/T4)

### Dead-letter channel
Messages that can't be processed go to a separate topic, so they are neither lost nor stored as real data.
- Used in: topic `<prefix>.readings.dlq`; `ingest/reading.go` `route` adds `error`, `mqtt_topic`, `received_at` headers and keeps the raw payload (001/T3); checked by `scripts/check-ingest.sh`; `worker/worker/consume.py` `DeadLetters` for messages that fail `readings.parse` (001/T4)

### Idempotent receiver
Because a message can arrive twice, saving it twice must give one row. We use `reading_id` and `ON CONFLICT DO NOTHING`.
- Used in: `worker/worker/store.py` `insert`, checked by `scripts/check-worker.sh` (001/T4)

### Batch insert
Write many rows in one statement: up to 500 messages or 200 ms.
- Used in: `worker/worker/store.py` `insert` (001/T4)

### Cache-aside
Keep the list of active sensors in memory and refresh it every 30 s, instead of asking the DB for every reading.
- Used in: `worker/worker/store.py` `Sensors` (001/T4)

### mTLS + topic ACL
Every client shows a certificate from our CA; its name (CN) becomes the username. The ACL lets each sensor write only to its own topic, and only ingest may read (ADR-0012).
- Used in: `deploy/dev/mosquitto.conf`, `deploy/dev/acl`, checked by `scripts/check-broker.sh` (001/T1)

### Contract-first
Write the message shape (JSON Schema) first, then the code. Each service tests its messages against it (ADR-0017).
- Used in: `contracts/` (001); `ingest/contract_test.go` (001/T3); `worker/tests/test_readings.py` (001/T4)

### Versioned migrations
Numbered SQL files, each applied once and recorded in `schema_migrations`. A file runs in one transaction, so a failed file leaves nothing behind (ADR-0015).
- Used in: `db/migrations/`, `worker/worker/migrate.py` (001/T2)

### Health endpoints
`/healthz` (alive), `/readyz` (dependencies reachable), `/metrics` (Prometheus).
- Used in: `ingest/health.go` (001/T3); `worker/worker/health.py` (001/T4)

### Config from env
All addresses, names and prefixes come from env, so one image serves every customer.
- Used in: `worker/worker/cli.py` (001/T2); `ingest/config.go` (001/T3); simulator (001)

## Frontend (planned)

### Container / presentational components
Container components load data; presentational components only show what they get. Keeps screens simple to test and reuse.
- Used in: decided in the UI spec

### Service with dependency injection
Angular services hold API calls and shared state; components get them injected.
- Used in: decided in the UI spec

## ➕ Adding a pattern
1. Add a row to the table and a section: 1–3 lines on what and why.
2. Add the tag in code.
3. Add the code place under "Used in".
