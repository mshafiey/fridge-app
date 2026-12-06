# 🗂️ Architecture Decision Records

Short notes on **what** we decided and **why**.

| # | Decision | Status |
|:--|:--|:--|
| [0001](0001-record-decisions.md) | Record decisions with ADRs | ✅ Accepted |
| [0002](0002-spec-driven.md) | Spec-driven development | ✅ Accepted |
| [0003](0003-prototype-first.md) | HTML prototype first | ✅ Accepted |
| [0004](0004-ponytail.md) | Use Ponytail for less code | ✅ Accepted |
| [0005](0005-secrets-local-env.md) | Secrets in local .env files | ✅ Accepted |
| [0006](0006-local-first-checks.md) | Local checks first, free GitHub Actions second | ✅ Accepted |
| [0007](0007-docker-hub-registry.md) | Images on Docker Hub (free) | ✅ Accepted |
| [0008](0008-fake-sensor-data.md) | Fake sensor data for heavy load | ✅ Accepted |
| [0009](0009-redpanda-queue.md) | Redpanda as the message queue | ✅ Accepted |
| [0010](0010-grpc-mtls-sensors.md) | Sensors talk to ingest over gRPC + mTLS | ♻️ Replaced by 0012 |
| [0011](0011-telegram-notifications.md) | Telegram bot for first notifications | ✅ Accepted |
| [0012](0012-mqtt-mtls-sensors.md) | Sensors use MQTT over mTLS | ✅ Accepted |
| [0013](0013-sensor-provisioning.md) | Simple sensor provisioning by admin | ✅ Accepted |
| [0014](0014-worker-drops-unknown-sensors.md) | Worker drops readings from unknown sensors | ✅ Accepted |
| [0015](0015-plain-sql-migrations.md) | Plain SQL migrations run by the worker | ✅ Accepted |
| [0016](0016-go-simulator.md) | Simulator written in Go | ✅ Accepted |
| [0017](0017-monorepo-contracts.md) | One repo, separate services, JSON Schema contracts | ✅ Accepted |
| [0018](0018-docs-in-code.md) | Docs in code: pattern tags, two doc sets, history in git | ✅ Accepted |
| [0019](0019-architecture-style.md) | Event-driven microservices, light ports and adapters inside | ✅ Accepted |
| [0020](0020-ingest-stable-mqtt-session.md) | Ingest keeps one MQTT session per replica | ✅ Accepted |

➕ New ADR: copy [`template.md`](template.md), use the next number, add a row above.
