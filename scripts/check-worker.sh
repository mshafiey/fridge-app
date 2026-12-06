#!/usr/bin/env bash
# pattern: Idempotent receiver · 001/T4 · docs/dev/patterns.md#idempotent-receiver
# Puts one reading on dev.readings twice and one from an unknown sensor; only the first is stored, once.
set -uo pipefail
cd "$(dirname "$0")/.."
compose() { docker compose -f deploy/dev/compose.yaml "$@"; }
sql() { compose exec -T db psql -U dev -d dev -tAc "$1"; }
fail=0
pass() { echo "ok   $1"; }
bad() { echo "FAIL $1"; fail=1; }

# Before the worker starts, so its first sensor list already has the test fridge.
sql "INSERT INTO places (name) SELECT 'Dev place' WHERE NOT EXISTS (SELECT 1 FROM places WHERE name = 'Dev place');
     INSERT INTO fridges (place_id, name, sensor_id, min_c, max_c)
     SELECT id, 'Test fridge A', 'test-sensor-a', 2, 8 FROM places WHERE name = 'Dev place'
     ON CONFLICT (sensor_id) DO NOTHING" >/dev/null || { bad "seed failed"; exit 1; }
compose --profile app up -d --build --wait worker || { bad "worker not ready"; exit 1; }

now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
known=$(cat /proc/sys/kernel/random/uuid)
ghost=$(cat /proc/sys/kernel/random/uuid)
msg() { echo "{\"reading_id\":\"$1\",\"measured_at\":\"$now\",\"temperature_c\":4.2,\"humidity_pct\":71,\"sensor_id\":\"$2\",\"received_at\":\"$now\"}"; }
produce() { compose exec -T redpanda rpk topic produce dev.readings -k "$1" >/dev/null; }
# One key = one partition, read in order: once the known reading is stored, the ghost one was read too.
{ msg "$ghost" ghost-sensor; msg "$known" test-sensor-a; msg "$known" test-sensor-a; } | produce test-sensor-a \
  || { bad "produce failed"; exit 1; }

stored() { sql "SELECT count(*) FROM readings WHERE reading_id = '$1'"; }
for _ in $(seq 20); do [ "$(stored "$known")" = 1 ] && break; sleep 0.5; done
[ "$(stored "$known")" = 1 ] && pass "reading stored once" || bad "reading stored $(stored "$known") times"
[ "$(stored "$ghost")" = 0 ] && pass "unknown sensor not stored" || bad "unknown sensor stored"

exit $fail
