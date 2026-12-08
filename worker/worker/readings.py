import json
import re
import uuid
from datetime import datetime

# Same limits as contracts/reading.schema.json; outside them a value can overflow the real column.
LIMITS = {"temperature_c": (-50, 60), "humidity_pct": (0, 100)}
# Same syntax as the contract and ingest: uuid.UUID and fromisoformat alone take more forms.
UUID_RE = re.compile(r"[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}")
RFC3339_RE = re.compile(r"\d{4}-\d{2}-\d{2}[Tt]\d{2}:\d{2}:\d{2}(\.\d+)?([Zz]|[+-]\d{2}:\d{2})")
FIELDS = {"reading_id", "measured_at", "temperature_c", "humidity_pct", "sensor_id", "received_at"}


def parse(value: bytes | None) -> dict:
    """Checks one queued reading (contracts/queued-reading.schema.json). Raises ValueError if it is bad.

    Ingest checks too, but one bad value here would fail a whole DB batch.
    """
    if not value:
        raise ValueError("empty message")
    msg = json.loads(value)  # bad JSON or bad UTF-8 is a ValueError
    if not isinstance(msg, dict) or set(msg) != FIELDS:
        raise ValueError("wrong fields")
    sensor_id = _text(msg, "sensor_id")
    if not sensor_id:
        raise ValueError("empty sensor_id")
    return {
        "sensor_id": sensor_id,
        "reading_id": uuid.UUID(_match(msg, "reading_id", UUID_RE)),
        "measured_at": _time(msg, "measured_at"),
        "received_at": _time(msg, "received_at"),
        "temperature_c": _number(msg, "temperature_c"),
        "humidity_pct": _number(msg, "humidity_pct"),
    }


def _text(msg, name):
    if not isinstance(msg[name], str):
        raise ValueError(f"{name} is not a string")
    return msg[name]


def _match(msg, name, pattern):
    if not pattern.fullmatch(_text(msg, name)):
        raise ValueError(f"{name} has the wrong format")
    return msg[name]


def _time(msg, name):
    at = datetime.fromisoformat(_match(msg, name, RFC3339_RE))
    if at.tzinfo is None:  # the DB would read it as server-local time
        raise ValueError(f"{name} has no time zone")
    return at


def _number(msg, name):
    v = msg[name]
    if isinstance(v, bool) or not isinstance(v, (int, float)):  # bool is a subclass of int
        raise ValueError(f"{name} is not a number")
    low, high = LIMITS[name]
    # Also refuses NaN and Infinity (json.loads takes them); compares huge ints without float overflow.
    if not low <= v <= high:
        raise ValueError(f"{name} out of physical limits")
    # Rounded: a tiny value like 1e-50 underflows the real column. Float: one type per column array.
    return round(float(v), 3)
