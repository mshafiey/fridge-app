# Tasks: Sensor readings (sensor → database)

| Status | Date | Plan |
|:--|:--|:--|
| ✅ Approved | 2026-12-06 | [plan.md](plan.md) |

Each task = one small PR. Keep order.
Every PR: code tags + `docs/dev/patterns.md` "Used in" (ADR-0018), `make check` green, reviews done.

- [x] **Task 1** — Dev stack (merged locally, no remote yet)
  - `deploy/dev/compose.yaml`: Mosquitto (8883, mTLS, ACL), Redpanda (`--smp 1 --memory 1G`), TimescaleDB.
  - `scripts/dev-certs.sh`: dev CA, broker cert, ingest cert; output in git-ignored `certs/`.
  - `make up`, `make down`; remove `src/` and `tests/` placeholders.
  - Done when: `make check` starts the stack and shows that a client without a cert is refused and that a sensor can't publish to another sensor's topic.

- [x] **Task 2** — Database + `worker migrate` (PR: #2)
  - `db/migrations/0001_init.sql`: `places`, `fridges`, `readings` hypertable + index.
  - `worker/` Python skeleton with `worker migrate` (plain SQL, numbered, applied once).
  - Done when: migrate runs twice without error and the tables exist.

- [x] **Task 3** — Ingest: MQTT → Redpanda (PR: #4)
  - Shared subscription, QoS 1, checks (JSON shape, physical limits, not >5 min in the future).
  - Parse `reading_id` (UUID) and `measured_at` for real: JSON Schema `format` is not checked by default, and one bad value would block a whole DB batch.
  - Good → `<prefix>.readings` (key = sensor ID); bad → `<prefix>.readings.dlq`; MQTT ack after Redpanda confirms.
  - `/healthz`, `/readyz`, `/metrics`; env config; Dockerfile.
  - Done when: unit + contract tests pass and a hand-published reading lands on the topic.

- [ ] **Task 4** — Worker: Redpanda → DB (PR: #5)
  - Consumer group `worker`; batches of 500 messages or 200 ms; `ON CONFLICT DO NOTHING`.
  - Sensor list cache (30 s); unknown or inactive sensors dropped and counted.
  - Offset commit after DB commit; `/healthz`, `/readyz`, `/metrics`; Dockerfile.
  - Done when: unit + contract tests pass and a reading on the topic is stored once.

- [ ] **Task 5** — Simulator + quick test (PR: #)
  - Go simulator: signs sensor certs with the dev CA, buffers when offline, profile `quick` (100 readings), writes `results/<run-id>.json`.
  - `make check` runs the full quick test (under 1 min): all stored once, unknown sensor dropped, bad reading in DLQ, worker restart loses nothing.
  - Done when: every acceptance criterion in the spec is covered by the quick test or a unit test.

- [ ] **Task 6** — Load test profiles (PR: #)
  - Profiles `steady`, `stepup`, `spike`; simulator image to run as a job on the local cluster.
  - Done when: each profile runs and writes a result file with throughput and p50/p95/p99 latency.

## Follow-ups (from PR #2 review)

- [ ] Backup and restore: a tested recovery plan before migrations run on production data.
- [ ] Decision (ADR): SQLAlchemy 2.x for DB access and Alembic for versioned migrations (incl. TimescaleDB DDL), for the next DB/API step.
