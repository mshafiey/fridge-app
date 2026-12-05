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

➕ New ADR: copy [`template.md`](template.md), use the next number, add a row above.
