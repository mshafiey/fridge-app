# pattern: Contract-first · 001/T4 · docs/dev/patterns.md#contract-first
import json
from pathlib import Path

import pytest
from jsonschema import Draft202012Validator
from referencing import Registry, Resource

from worker.readings import parse

CONTRACTS = Path("contracts")
GOOD = {
    "reading_id": "0b9c2f4e-8a1d-4c3b-9e7f-1a2b3c4d5e6f",
    "measured_at": "2026-12-05T10:15:00Z",
    "temperature_c": 4.2,
    "humidity_pct": 71,
    "sensor_id": "s-1",
    "received_at": "2026-12-05T10:15:00.123456789Z",
}


def queued_schema():
    schemas = {p.name: json.loads(p.read_text()) for p in CONTRACTS.glob("*.json")}
    registry = Registry().with_resources((n, Resource.from_contents(s)) for n, s in schemas.items())
    return Draft202012Validator(schemas["queued-reading.schema.json"], registry=registry)


def test_good_message_matches_contract_and_parses():
    queued_schema().validate(GOOD)
    r = parse(json.dumps(GOOD).encode())
    assert r["sensor_id"] == "s-1" and r["humidity_pct"] == 71.0
    assert r["measured_at"].utcoffset().total_seconds() == 0


@pytest.mark.parametrize("change", [
    {"reading_id": "not-a-uuid"},
    {"reading_id": 5},
    {"reading_id": "0b9c2f4e8a1d4c3b9e7f1a2b3c4d5e6f"},  # no hyphens
    {"measured_at": "2026-W49-6T10:15:00Z"},  # ISO week date, not RFC 3339
    {"measured_at": "yesterday"},
    {"measured_at": "2026-12-05T10:15:00"},  # no time zone
    {"temperature_c": "4.2"},
    {"temperature_c": True},
    {"temperature_c": 1e39},  # would overflow the real column
    {"humidity_pct": 100.5},
    {"humidity_pct": None},
    {"sensor_id": ""},
    {"extra": 1},
])
def test_bad_message_is_refused(change):
    with pytest.raises(ValueError):
        parse(json.dumps(GOOD | change).encode())


@pytest.mark.parametrize("value", [None, b"", b"{", b"[]", b"\xff", b'{"temperature_c": NaN}'])
def test_broken_message_is_refused(value):
    with pytest.raises(ValueError):
        parse(value)


@pytest.mark.parametrize("raw", ["NaN", "Infinity", "1" + "0" * 400])
def test_non_finite_or_huge_number_is_refused(raw):
    msg = json.dumps(GOOD).replace('"temperature_c": 4.2', f'"temperature_c": {raw}')
    with pytest.raises(ValueError):
        parse(msg.encode())


def test_tiny_value_is_rounded_to_fit_the_db():
    assert parse(json.dumps(GOOD | {"humidity_pct": 1e-50}).encode())["humidity_pct"] == 0.0


def test_missing_field_is_refused():
    msg = dict(GOOD)
    del msg["received_at"]
    with pytest.raises(ValueError):
        parse(json.dumps(msg).encode())
