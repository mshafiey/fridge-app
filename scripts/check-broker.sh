#!/usr/bin/env bash
# pattern: mTLS + topic ACL · 001/T1 · docs/adr/0012-mqtt-mtls-sensors.md
# Proves the broker refuses clients without a cert and blocks cross-topic writes.
set -uo pipefail
cd "$(dirname "$0")/.."
# Test clients run in their own container, so the broker never sees client or CA keys.
client() {
  docker run --rm -i --network fridge-dev_default -v "$PWD/certs:/certs:ro" \
    eclipse-mosquitto:2.0.20 sh -c "$1"
}
base="-h mosquitto -p 8883 --cafile /certs/ca.crt"
as() { echo "--cert /certs/$1.crt --key /certs/$1.key"; }
fail=0
pass() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

# 1. Same publish with and without a cert: only the cert must make the difference.
if ! client "mosquitto_pub $base $(as test-sensor-a) -t dev/sensors/test-sensor-a/readings -m hi"; then
  bad "broker not reachable with a valid cert"
elif client "mosquitto_pub $base -t dev/sensors/x/readings -m hi" 2>/dev/null; then
  bad "client without cert was accepted"
else
  pass "client without cert refused"
fi

# 2+3. One subscriber session: spoof first, then a control on the own topic.
# Getting only "own" proves the subscriber was ready and the spoof was dropped.
got=$(client "mosquitto_sub $base $(as ingest) -t 'dev/sensors/+/readings' -C 2 -W 5 & sleep 2
  mosquitto_pub $base $(as test-sensor-a) -q 1 -t dev/sensors/test-sensor-b/readings -m spoof
  mosquitto_pub $base $(as test-sensor-a) -q 1 -t dev/sensors/test-sensor-a/readings -m own
  wait" 2>/dev/null)
case "$got" in
  own) pass "sensor can publish to its own topic"; pass "sensor can't publish to another sensor's topic" ;;
  *spoof*) bad "cross-topic publish got through" ;;
  *) bad "subscriber got nothing (not ready or own topic blocked): '$got'" ;;
esac

exit $fail
