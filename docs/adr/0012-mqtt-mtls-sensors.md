# ADR-0012: Sensors use MQTT over mTLS

| Status | Date | Deciders |
|:--|:--|:--|
| ✅ Accepted | 2026-12-05 | Project owner |

## 📌 Context
We want real sensors from the market. Most of them speak MQTT, not gRPC (replaces ADR-0010). The link must stay secure.

## 🎯 Decision
**Sensors publish to a Mosquitto MQTT broker over TLS with one client certificate per sensor (mTLS). The Go ingest service subscribes and writes to the queue.**

## 💡 Why
- MQTT is the standard for IoT sensors: works with real devices.
- mTLS: a sensor without a valid certificate cannot connect.
- Broker ACL: each sensor may only publish to its own topic (`sensors/<sensor-id>/readings`).

## 🌐 Network path
Sensors connect **directly** to the broker, not through Cloudflare. Everything else (UI, API) stays behind Cloudflare.

## 🛡️ Against fake sensors
1. Only port 8883 (MQTT over TLS) is open. Plain 1883 is off.
2. Each sensor has its own certificate from our own CA. No valid certificate, no connection.
3. Certificate name = sensor ID. The broker ACL lets it publish only to its own topic.
4. Stolen or retired sensor: its certificate goes on the revocation list (CRL).
5. Messages from sensors not registered as an active fridge are dropped (by the worker, see ADR-0014).
6. Ingest drops readings outside physical limits (e.g. below -50 °C or above 60 °C).
7. Broker limits connections and message rate per client.
8. Later, with real hardware: keep the private key in a secure chip on the sensor.

## ⚖️ Options we looked at
| Option | Good | Bad |
|:--|:--|:--|
| MQTT + mTLS (Mosquitto) | Works with market sensors, small broker | One more service |
| gRPC + mTLS | Fast, typed, no broker | Few real sensors support it |
| MQTT with username/password | Simple | Weaker than certificates |

## 🔁 What changes
- Good: real sensors plug in; strong per-device identity.
- Cost: broker to run; we issue and rotate sensor certificates.
