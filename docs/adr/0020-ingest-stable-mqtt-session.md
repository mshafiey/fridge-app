# ADR-0020: Ingest keeps one MQTT session per replica

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-06 | Project owner |

## 📌 Context
Ingest acks a reading only after Redpanda has it. If ingest stops before the ack, the broker must send that reading again.
The broker only does this for a persistent session (clean session off), and only to a client with the same client ID.
A Kubernetes Deployment gives each new pod a new name, so the old session and its readings would be left behind.

## 🎯 Decision
**Ingest uses a persistent MQTT session with a stable client ID per replica: it runs as a StatefulSet, and the client ID is the customer prefix plus the pod name (`acme-ingest-0`, `acme-ingest-1`, ...).**

## 💡 Why
- No lost readings when a pod restarts: the same name picks up its session.
- No config per pod: the hostname is the pod name; `MQTT_CLIENT_ID` can override it.
- The prefix keeps IDs apart on the shared broker: client IDs are broker-wide.
- On connection loss ingest exits instead of reconnecting, so an ack never goes to the wrong message.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| StatefulSet + persistent session | Nothing lost on restart | Scaling down leaves that replica's session behind |
| Deployment + clean session | Simple scaling | Readings in flight are lost on every restart |
| MQTT 5 session expiry | Old sessions clean themselves up | Needs another client library; later, if needed |

## 🔁 What changes
- Good: restarts and rolling updates lose nothing.
- Assumption: acks go out in the order Redpanda confirms, not the order readings arrived. Mosquitto accepts this; MQTT 3.1.1 asks for arrival order, so check it before moving to another broker.
- Cost: when scaling down, remove the old session (or reconnect once with clean session) so its readings are not held.
