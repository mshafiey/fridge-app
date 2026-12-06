#!/usr/bin/env bash
# Proves the broker refuses clients without a cert and blocks cross-topic writes.
set -uo pipefail
cd "$(dirname "$0")/.."
mq() { docker compose -f deploy/dev/compose.yaml exec -T mosquitto "$@"; }
base=(-h localhost -p 8883 --cafile /mosquitto/certs/ca.crt)
as() { echo --cert "/mosquitto/certs/$1.crt" --key "/mosquitto/certs/$1.key"; }
fail=0
pass() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

# 1. No client certificate → refused.
if mq mosquitto_pub "${base[@]}" -t dev/sensors/x/readings -m hi >/dev/null 2>&1; then
  bad "client without cert was accepted"; else pass "client without cert refused"; fi

# Publish as test-sensor-a to a topic; print what ingest receives (or nothing).
deliver() {
  mq sh -c "mosquitto_sub ${base[*]} $(as ingest) -t 'dev/sensors/+/readings' -C 1 -W 3 & sleep 1;
    mosquitto_pub ${base[*]} $(as test-sensor-a) -q 1 -t '$1' -m '$2'; wait" 2>/dev/null
}

# 2. Own topic → delivered (shows the test itself works).
[[ "$(deliver dev/sensors/test-sensor-a/readings own)" == own ]] \
  && pass "sensor can publish to its own topic" || bad "sensor could not publish to its own topic"

# 3. Another sensor's topic → dropped.
[[ -z "$(deliver dev/sensors/test-sensor-b/readings spoof)" ]] \
  && pass "sensor can't publish to another sensor's topic" || bad "cross-topic publish got through"

exit $fail
