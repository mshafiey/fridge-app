import math
import time

INSERT = """
INSERT INTO readings (measured_at, fridge_id, reading_id, temperature_c, humidity_pct, received_at)
SELECT * FROM unnest(%s::timestamptz[], %s::bigint[], %s::uuid[], %s::real[], %s::real[], %s::timestamptz[])
ON CONFLICT DO NOTHING
"""


# pattern: Batch insert · 001/T4 · docs/dev/patterns.md#batch-insert
# pattern: Idempotent receiver · 001/T4 · docs/dev/patterns.md#idempotent-receiver
def insert(conn, rows: list[tuple]) -> int:
    """Saves rows (measured_at, fridge_id, reading_id, temperature_c, humidity_pct, received_at)
    in one statement. Returns how many were new; the rest were duplicates."""
    if not rows:
        return 0
    return conn.execute(INSERT, [list(col) for col in zip(*rows)]).rowcount


# pattern: Cache-aside · 001/T4 · docs/dev/patterns.md#cache-aside
class Sensors:
    """Active sensor IDs → fridge IDs, reloaded from the DB at most every `ttl` seconds."""

    def __init__(self, ttl: float = 30):
        self.ttl, self.loaded_at, self.fridges = ttl, -math.inf, {}

    def get(self, conn) -> dict[str, int]:
        if time.monotonic() - self.loaded_at >= self.ttl:
            self.fridges = dict(conn.execute("SELECT sensor_id, id FROM fridges WHERE active").fetchall())
            self.loaded_at = time.monotonic()
        return self.fridges
