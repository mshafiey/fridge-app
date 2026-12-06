#!/usr/bin/env bash
# pattern: Dead-letter channel · 001/T3 · docs/dev/patterns.md#dead-letter-channel
# Publishes a good and a bad reading by hand; each must land on its own Redpanda topic.
set -uo pipefail
cd "$(dirname "$0")/.."
compose() { docker compose -f deploy/dev/compose.yaml "$@"; }
client() { compose --profile test run --rm -T mqtt-client sh -c "$1"; }
fail=0
pass() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

# Ready = connected and subscribed, so the readings below are not missed.
client 'for i in $(seq 30); do wget -qO- http://ingest:8080/readyz >/dev/null 2>&1 && exit 0; sleep 1; done; exit 1' \
  || { bad "ingest not ready"; exit 1; }

now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
good=$(cat /proc/sys/kernel/random/uuid)
hot=$(cat /proc/sys/kernel/random/uuid)
pub() {
  client "mosquitto_pub -h mosquitto -p 8883 --cafile /certs/ca.crt --cert /certs/test-sensor-a.crt \
    --key /certs/test-sensor-a.key -q 1 -t dev/sensors/test-sensor-a/readings \
    -m '{\"reading_id\":\"$1\",\"measured_at\":\"$now\",\"temperature_c\":$2,\"humidity_pct\":71}'"
}
pub "$good" 4.2 && pub "$hot" 99 || { bad "publish failed"; exit 1; }

# Reads the whole topic for 5 s and looks for the reading ID ("timeout" always ends the read with 124).
on() { { compose exec -T redpanda timeout 5 rpk topic consume "$1" -o start -f '%v\n' 2>/dev/null || true; } | grep -q "$2"; }
on dev.readings "$good" && pass "good reading on dev.readings" || bad "good reading not on dev.readings"
on dev.readings.dlq "$hot" && pass "bad reading on dev.readings.dlq" || bad "bad reading not on dev.readings.dlq"
on dev.readings "$hot" && bad "bad reading also on dev.readings"

exit $fail
