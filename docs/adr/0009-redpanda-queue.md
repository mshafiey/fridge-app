# ADR-0009: Redpanda as the message queue

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
The Go ingest service must write sensor messages fast and never wait on the database. A Python worker reads them later.

## 🎯 Decision
**Use Redpanda (Kafka API) as the queue between ingest and worker.**

## 💡 Why
- Kafka API: standard clients in Go and Python, easy to switch to Kafka later.
- One small binary, no ZooKeeper/JVM: fits a small local cluster.
- Different job from the MQTT broker (ADR-0012): the broker is the front door for devices; Redpanda is the durable log for services (replay, consumer groups, no loss when the worker is down).
- Flow: sensors → Mosquitto → Go ingest → Redpanda → Python worker → Postgres.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| Redpanda | Kafka API, light, fast | Source-available license (BSL) |
| Apache Kafka | The standard, fully open | Heavier (JVM), more to run |
| NATS JetStream | Very light, also speaks MQTT | Different API, less to learn for Kafka |
| No queue (worker reads MQTT) | Fewer parts | No replay, data lost if worker is down |

## 🔁 What changes
- Good: fast writes, replay of old messages.
- Cost: one more service to run.
