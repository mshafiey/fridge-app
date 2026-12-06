# Fridge App

Refrigerator temperature management service. Kubernetes-friendly (container image, health/readiness endpoints, config via env).

## Status (2026-12-06)
- `main` has the plan: decisions, ADRs 0009–0019, prototype, spec 001, `docs/dev/` (architecture, patterns).
- Prototype: `prototype/` has dashboard, fridges, places, people (fake data).
- Spec 001 `specs/001-sensor-readings/`: `spec.md` + `plan.md` approved, `contracts/` added, `tasks.md` approved (6 tasks).
- GitHub: https://github.com/mshafiey/fridge-app (public). Tasks 1–3 merged. Task 4 (worker) in PR #5: all reviews done, waiting for owner (`fastprompt`) approval. Follow-ups from PR #2 in `tasks.md`.
- Next: after PR #5 merges, Task 5 (simulator + quick test).
- Ask the user one question at a time when deciding things.

## Product
- Goal (step 1): collect temperature and humidity per fridge and alert fast when a fridge is out of its safe range.
- Later (not now): electricity use, to find fridges that waste power and when a new fridge pays for itself.
- One deployment per customer (single-tenant). Each customer has many fridges in many places.
- Shared infrastructure, separated per customer:
  - Postgres: one shared server, one database per customer (own user, no access to others).
  - Redpanda: shared, one topic prefix per customer (e.g. `acme.readings`).
  - MQTT broker: shared, one topic prefix per customer (e.g. `acme/sensors/<id>/readings`).
- All addresses, names and prefixes come from env config, so a customer can move to its own servers by changing config only.
- Kubernetes-first: container images, health/readiness, config via env. Cluster setup is out of scope here.
- Fridge data (relational): name, brand, model, place, safe temperature range, sensor ID. Map location stored for later (outside temperature).
- Sensors send temperature + humidity on a fixed interval (interval decided later, once we have data).
- Fast notification to the responsible person when something is wrong. First channel: Telegram bot (ADR-0011).
- Alerts: reading outside the safe range, and "sensor silent" after 3 missed readings.
- Adding a fridge: an Admin registers the fridge and sensor ID; the app issues the sensor certificate (ADR-0013). Admin UI stays simple; API and secure link matter most.
- Sensors buffer readings when offline and send them later. Each reading has its own time and ID; saving is idempotent (no duplicates).
- Sensors are faked by a simulator app for now; it also works as the load tester (thousands of readings per second).
- Redpanda stays in step 1: the goal is a best-practice microservice design that holds under load tests.

## Architecture (agreed)
- **Sensor link:** MQTT over mTLS, sensors connect directly to a Mosquitto broker, not through Cloudflare (ADR-0012).
- **Ingest (Go):** subscribes to the broker and only writes messages to the queue. No waiting on the DB.
- **Queue:** Redpanda (Kafka API), ADR-0009.
- **Worker (Python):** reads the queue, saves data, runs background jobs (dashboard data, alerts).
- **DB:** PostgreSQL + TimescaleDB.
- **UI:** Angular, clean and clear. Design with the `frontend-design` plugin.
- **Auth/access:** Cloudflare Zero Trust in front of everything; only Cloudflare reaches the app.

## Open items
- Report interval.

## Standalone rule
- This repo is public and must work on its own. Everything needed to build, run and test it lives here.
- Never mention private planning, personal rules or other private material in this repo.
- Talk to sibling projects only through documented interfaces (images, Helm values, APIs, kubeconfig).

## Workflow (fast + reviewed)
1. Small change on a branch.
2. Run tests/lint locally (`make check`).
3. Claude review: `/code-review` and `/security-review`.
4. Codex review (second opinion) before merge.
5. Fix findings, then merge. Ask the user when unsure.

## How to answer
- Short and simple. Plain, everyday English (the user's second language).
- Long topic: split into numbered parts, one short line each. Explain a part only when asked.

## Code and decisions
- Follow `docs/code-style.md` — small, clean, clear.
- Every important decision → new ADR in `docs/adr/` (copy `template.md`).

## How we build
1. Idea
2. HTML prototype (`prototype/`)
3. `spec.md` — what + why
4. `plan.md` — how
5. `tasks.md` — small steps
6. 1 task = 1 PR → review → merge
- Details: `specs/README.md`. Prototype rules: `prototype/README.md`.
- Ponytail plugin is enabled in `.claude/settings.json`: write the minimum code needed.
