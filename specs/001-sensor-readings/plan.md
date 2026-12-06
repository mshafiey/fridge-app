# Plan: Sensor readings (sensor → database)

| Status | Date | Spec |
|:--|:--|:--|
| ✅ Approved | 2026-12-06 | [spec.md](spec.md) |

## 🔀 Flow
```
simulator ──MQTT+mTLS──▶ Mosquitto ──▶ ingest (Go) ──▶ Redpanda ──▶ worker (Python) ──▶ TimescaleDB
                                            │                          │
                                            └──▶ <prefix>.readings.dlq ◀┘ (bad messages)
```

## 📁 Repo layout
```
contracts/     JSON Schema of every message (shared by all services)
ingest/        Go service: MQTT → Redpanda
worker/        Python service: Redpanda → DB, migrations
simulator/     Go app: fake sensors, quick + load tests, result file
deploy/dev/    compose.yaml, mosquitto.conf, acl
db/migrations/ plain SQL files, numbered
scripts/       dev-certs.sh
```
Kubernetes files are not in this repo; each service ships an image and reads env.

## 🧱 Parts
| Part | Change |
|:--|:--|
| Broker | Mosquitto 2, port 8883 only. `require_certificate true`, `use_identity_as_username true` (cert CN = sensor ID). ACL: `pattern write <prefix>/sensors/%u/readings`; only the ingest user may read. |
| Ingest | Shared subscription `$share/ingest/<prefix>/sensors/+/readings`, QoS 1, so more replicas share the load. Sensor ID from the topic. Checks JSON shape, physical limits, `measured_at` not >5 min ahead. Good → `<prefix>.readings`, key = sensor ID. Bad → `<prefix>.readings.dlq`. Acks MQTT only after Redpanda confirms (no loss). Client: franz-go, idempotent producer, `acks=all`. |
| Queue | Redpanda topics `<prefix>.readings` (12 partitions, 7 days retention) and `<prefix>.readings.dlq`. |
| Worker | Consumer group `worker`. Reads batches (up to 500 messages or 200 ms). Drops unknown or inactive sensors (sensor list cached, refreshed every 30 s) and counts them. Inserts the batch in one statement with `ON CONFLICT DO NOTHING`. Commits offsets only after the DB commit. Client: confluent-kafka, DB: psycopg 3. |
| Simulator | Go. Signs its own sensor certificates with the dev CA (dev only). Profiles: `quick`, `steady`, `stepup`, `spike`. Buffers when disconnected. At the end, reads the DB and writes `results/<run-id>.json`. |
| Certs | `scripts/dev-certs.sh`: dev CA, broker cert, ingest client cert. Dev only, kept out of git. |
| Health | Every service: `/healthz` (alive), `/readyz` (broker, queue, DB reachable), `/metrics` (Prometheus). |

## 📨 Message
Sensor → broker:
```json
{"reading_id": "0b9c…", "measured_at": "2026-12-05T10:15:00Z", "temperature_c": 4.2, "humidity_pct": 71}
```
Ingest → Redpanda adds `sensor_id` and `received_at`.

Schemas: `contracts/reading.schema.json` and `contracts/queued-reading.schema.json`. Go and Python tests validate their messages against them.

## 🗄️ Data
```sql
places   (id, name, address, lat, lng)
fridges  (id, place_id, name, brand, model, sensor_id UNIQUE, min_c, max_c, active)
readings (measured_at, fridge_id, reading_id, temperature_c, humidity_pct, received_at, stored_at DEFAULT now(),
          PRIMARY KEY (reading_id, measured_at))   -- hypertable on measured_at, 1-day chunks
INDEX readings (fridge_id, measured_at DESC)
```
- The primary key includes `measured_at` because TimescaleDB needs the time column in unique keys.
- Migrations: numbered SQL files, applied by `worker migrate` (an init step in the cluster).
- `people` and alerts come in the next spec.

## ⚙️ Config (env)
| Name | Example |
|:--|:--|
| `CUSTOMER_PREFIX` | `acme` |
| `MQTT_URL` | `mqtts://mosquitto:8883` |
| `MQTT_CA_FILE`, `MQTT_CERT_FILE`, `MQTT_KEY_FILE` | `/certs/...` |
| `KAFKA_BROKERS` | `redpanda:9092` |
| `DATABASE_URL` | `postgres://acme:…@db/acme` |

## 🧪 Tests
- **Contract:** each service checks the messages it writes and reads against `contracts/`.
- **Unit:** ingest validation (good, bad JSON, limits, future time); worker batch insert and duplicate drop.
- **Quick test** (`make check`, under 1 min): compose up, simulator `quick` (100 readings), check all stored once, plus:
  - client without cert is refused;
  - sensor publishing to another sensor's topic is rejected;
  - unknown sensor's readings are not stored;
  - bad reading lands in the DLQ;
  - worker stopped then started: nothing lost.
- **Load tests** on the local cluster: simulator runs as a job with profile `steady`, `stepup` or `spike`; results in `results/`.

## ⚠️ Risks
- Weak WSL machine: run Redpanda with `--smp 1 --memory 1G`; load tests only on the local cluster.
- Mosquitto is single-threaded: it may be the first thing to break. That is what the step-up test is for.
- Sensor clock wrong: future readings are dropped; old buffered ones are kept.
- Many simulator certs: signed in memory, so thousands take seconds.

## 🧩 Patterns
| Part | Pattern | Why |
|:--|:--|:--|
| Ingest + worker | Competing consumers | More copies share the load |
| Redpanda | Queue-based load leveling | Bursts wait in the queue, the DB is not flooded |
| Ingest | Save-then-confirm (at-least-once) | MQTT ack only after Redpanda has it: nothing lost |
| Ingest + worker | Dead-letter channel | Bad messages are kept aside, not lost or stored |
| Worker | Idempotent receiver | Same reading twice = one row |
| Worker | Batch insert | Fewer DB round trips |
| Worker | Cache-aside | Sensor list in memory, refreshed every 30 s |
| All | Contract-first | `contracts/` written before the code |
| All | Health endpoints, config from env | Kubernetes can run and check them |

Each pattern gets one tag in code and a section in [`docs/dev/patterns.md`](../../docs/dev/patterns.md) (ADR-0018).

## 🗂️ ADRs
- ADR-0014: the worker drops unknown sensors (updates ADR-0012).
- ADR-0015: plain SQL migrations run by `worker migrate`.
- ADR-0016: simulator in Go.
- ADR-0017: one repo, separate services, JSON Schema contracts.
- ADR-0018: pattern tags in code, `docs/dev/` + `docs/ai/`, history in git.
