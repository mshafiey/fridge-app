# Spec: Sensor readings (sensor → database)

| Status | Date | Prototype |
|:--|:--|:--|
| 📝 Draft | 2026-12-05 | `prototype/index.html` (shows the stored readings) |

## 🎯 Goal
Every reading a registered sensor sends reaches the database once: fast, secure and with nothing lost, even under heavy load.

## 👤 User stories
- As a customer, I want every temperature and humidity reading saved, so that I can trust the dashboard and reports.
- As an operator, I want fake sensors rejected, so that nobody can feed false data.
- As a developer, I want to load-test with the simulator, so that I know the system holds thousands of readings per second.

## 📨 The reading
A sensor publishes one message per reading:

| Field | Meaning |
|:--|:--|
| `reading_id` | Unique ID made by the sensor (UUID). Used to drop duplicates. |
| `measured_at` | When the sensor measured it (UTC). Not when it arrived. |
| `temperature_c` | Temperature in °C. |
| `humidity_pct` | Relative humidity in %. |

The sensor ID is **not** trusted from the message: it comes from the sensor's certificate and topic.

## ✅ Acceptance criteria
- [ ] Given a registered sensor with a valid certificate, when it publishes a reading, then the reading is in the database within 5 seconds.
- [ ] Given a client without a valid certificate, when it connects, then the broker refuses it.
- [ ] Given sensor A, when it publishes to sensor B's topic, then the broker rejects it.
- [ ] Given a sensor not registered or not active, when it publishes, then the reading is dropped and counted.
- [ ] Given a reading outside physical limits (below -50 °C, above 60 °C, humidity outside 0–100 %) or with a broken format, then it goes to the dead-letter topic, not the database.
- [ ] Given a reading with `measured_at` more than 5 minutes in the future, then it is dropped and counted.
- [ ] Given the same `reading_id` twice, then it is stored once.
- [ ] Given a sensor that was offline, when it sends buffered readings, then they are stored with their own `measured_at`.
- [ ] Given the worker is stopped, when readings keep coming, then none are lost and all are stored after it restarts.
- [ ] Each service has liveness and readiness endpoints and reads all config from env.

## 🏋️ Tests with the simulator
Same simulator, different sizes:

| Test | Where | Load | Pass |
|:--|:--|:--|:--|
| Quick test | Dev machine, every change (`make check`) | About 100 readings, under 1 minute | All stored once, no errors |
| Steady | Local cluster | 1,000 readings/s for 10 min | Nothing lost, lag stays low |
| Step up | Local cluster | +500 readings/s every 2 min until it breaks | We know the max and what breaks first |
| Spike | Local cluster | Jump from 100 to 5,000 readings/s for 1 min | Nothing lost, worker catches up after |

The local cluster tests run on demand, not on every change. Later the same tests run on a real cluster.

- [ ] The simulator writes a result file (JSON) per run: readings sent, stored, lost, duplicates, end-to-end delay (p50/p95/p99), and errors.
- [ ] Services expose metrics: readings in/out per second, consumer lag, DB write time.
- [ ] Results are kept per run, so we can compare runs and fix what breaks.

## 🚫 Out of scope
- Alerts and Telegram (next spec).
- Issuing sensor certificates from the app (we use test certificates from a script for now).
- Dashboard and API for the UI.
- Electricity data.

## ❓ Open questions
- Message format: JSON (easy for market sensors) or Protobuf (smaller, faster)?
