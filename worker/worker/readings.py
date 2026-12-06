import json
import math
import uuid
from datetime import datetime

# Same limits as contracts/reading.schema.json; outside them a value can overflow the real column.
LIMITS = {"temperature_c": (-50, 60), "humidity_pct": (0, 100)}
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
        "reading_id": uuid.UUID(_text(msg, "reading_id")),
        "measured_at": _time(msg, "measured_at"),
        "received_at": _time(msg, "received_at"),
        "temperature_c": _number(msg, "temperature_c"),
        "humidity_pct": _number(msg, "humidity_pct"),
    }


def _text(msg, name):
    if not isinstance(msg[name], str):
        raise ValueError(f"{name} is not a string")
    return msg[name]


def _time(msg, name):
    at = datetime.fromisoformat(_text(msg, name))
    if at.tzinfo is None:  # the DB would read it as server-local time
        raise ValueError(f"{name} has no time zone")
    return at


def _number(msg, name):
    v = msg[name]
    # json.loads takes NaN and Infinity; bool is a subclass of int
    if isinstance(v, bool) or not isinstance(v, (int, float)) or not math.isfinite(v):
        raise ValueError(f"{name} is not a number")
    low, high = LIMITS[name]
    if not low <= v <= high:
        raise ValueError(f"{name} out of physical limits")
    # Rounded: a tiny value like 1e-50 underflows the real column. Float: one type per column array.
    return round(float(v), 3)
