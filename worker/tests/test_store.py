import json
from pathlib import Path

import psycopg
import pytest

from worker.consume import handle
from worker.migrate import migrate
from worker.store import Sensors
from test_readings import GOOD


class Msg:
    def __init__(self, **change):
        self._value = json.dumps(GOOD | change).encode()

    def value(self):
        return self._value

    def error(self):
        return None


@pytest.fixture
def db(fresh_db):
    migrate(fresh_db, Path("db/migrations"))
    with psycopg.connect(fresh_db, autocommit=True) as conn:
        place = conn.execute("INSERT INTO places (name) VALUES ('p') RETURNING id").fetchone()[0]
        conn.execute(
            "INSERT INTO fridges (place_id, name, sensor_id, min_c, max_c, active)"
            " VALUES (%s, 'a', 's-1', 2, 8, true), (%s, 'b', 's-off', 2, 8, false)",
            (place, place),
        )
        yield conn


def count(conn):
    return conn.execute("SELECT count(*) FROM readings").fetchone()[0]


def test_same_reading_is_stored_once(db):
    dead = []
    handle([Msg(), Msg()], db, Sensors(), lambda m, e: dead.append(e))
    handle([Msg()], db, Sensors(), lambda m, e: dead.append(e))
    assert count(db) == 1 and dead == []


def test_unknown_and_inactive_sensors_are_dropped(db):
    handle([Msg(sensor_id="ghost"), Msg(sensor_id="s-off")], db, Sensors(), lambda m, e: None)
    assert count(db) == 0


def test_bad_message_goes_to_dlq_and_batch_still_saves(db):
    dead = []
    handle([Msg(temperature_c="hot"), Msg()], db, Sensors(), lambda m, e: dead.append(e))
    assert count(db) == 1 and dead == ["temperature_c is not a number"]


def test_huge_number_goes_to_dlq_and_batch_still_saves(db):
    dead = []
    huge = Msg()
    huge._value = huge._value.replace(b'"temperature_c": 4.2', b'"temperature_c": 1' + b"0" * 400)
    handle([huge, Msg()], db, Sensors(), lambda m, e: dead.append(e))
    assert count(db) == 1 and dead == ["temperature_c out of physical limits"]


def test_tiny_value_is_stored(db):
    handle([Msg(humidity_pct=1e-50)], db, Sensors(), lambda m, e: None)
    assert count(db) == 1


def test_sensor_list_is_cached(db):
    sensors = Sensors(ttl=60)
    assert "s-new" not in sensors.get(db)
    db.execute("INSERT INTO fridges (place_id, name, sensor_id, min_c, max_c) SELECT id, 'c', 's-new', 2, 8 FROM places")
    assert "s-new" not in sensors.get(db)
    sensors.ttl = 0
    assert "s-new" in sensors.get(db)
