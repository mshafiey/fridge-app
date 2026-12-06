#!/usr/bin/env bash
# pattern: mTLS + topic ACL · 001/T1 · docs/dev/patterns.md#mtls--topic-acl
# Proves the broker refuses clients without a cert and blocks cross-topic writes.
set -uo pipefail
cd "$(dirname "$0")/.."
# Test client runs in the same Compose project, so the broker never sees client or CA keys.
client() { docker compose -f deploy/dev/compose.yaml --profile test run --rm -T mqtt-client sh -c "$1"; }
base="-h mosquitto -p 8883 --cafile /certs/ca.crt"
as() { echo "--cert /certs/$1.crt --key /certs/$1.key"; }
fail=0
pass() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

# 1. Same publish with and without a cert: only the cert must make the difference.
if ! client "mosquitto_pub $base $(as test-sensor-a) -t dev/sensors/test-sensor-a/readings -m hi"; then
  bad "broker not reachable with a valid cert"
else
  out=$(client "mosquitto_pub $base -t dev/sensors/x/readings -m hi" 2>&1)
  # Mosquitto drops the TLS handshake, so the client sees "connection was lost".
  [[ $? -ne 0 && "$out" == *"connection was lost"* ]] \
    && pass "client without cert refused" || bad "no-cert client not refused as expected: '$out'"
fi

# 2+3. One subscriber: "ready", then the spoof, then "done", all from test-sensor-a.
# Getting "ready" proves the subscriber was listening before the spoof was sent.
got=$(client "mosquitto_sub $base $(as ingest) -t 'dev/sensors/+/readings' -C 3 -W 5 & sleep 2
  pub() { mosquitto_pub $base $(as test-sensor-a) -q 1 -t dev/sensors/\$1/readings -m \$2; }
  pub test-sensor-a ready && pub test-sensor-b spoof && pub test-sensor-a done
  wait" 2>/dev/null)
case "$got" in
  *spoof*) bad "cross-topic publish got through" ;;
  $'ready\ndone') pass "sensor can publish to its own topic"; pass "sensor can't publish to another sensor's topic" ;;
  *) bad "subscriber not ready or publish failed, test inconclusive: '$got'" ;;
esac

exit $fail
