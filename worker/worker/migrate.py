# pattern: Versioned migrations · 001/T2 · docs/dev/patterns.md#versioned-migrations
from pathlib import Path

import psycopg

LOCK_ID = 1001  # pg advisory lock: one migrator at a time when several pods start


def migrate(dsn: str, folder) -> list[str]:
    """Apply new numbered SQL files in order, each in its own transaction. Returns the names applied."""
    applied = []
    with psycopg.connect(dsn, autocommit=True) as conn:
        conn.execute("SELECT pg_advisory_lock(%s)", (LOCK_ID,))
        conn.execute(
            "CREATE TABLE IF NOT EXISTS schema_migrations"
            " (name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())"
        )
        done = {row[0] for row in conn.execute("SELECT name FROM schema_migrations")}
        for file in sorted(Path(folder).glob("*.sql")):
            if file.name in done:
                continue
            with conn.transaction():
                conn.execute(file.read_text())
                conn.execute("INSERT INTO schema_migrations (name) VALUES (%s)", (file.name,))
            applied.append(file.name)
    return applied
