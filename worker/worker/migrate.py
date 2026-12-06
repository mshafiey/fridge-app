# pattern: Versioned migrations · 001/T2 · docs/dev/patterns.md#versioned-migrations
import hashlib
from pathlib import Path

import psycopg

LOCK_ID = 1001  # pg advisory lock: one migrator at a time when several pods start


def migrate(dsn: str, folder) -> list[str]:
    """Apply new numbered SQL files in order, each in its own transaction. Returns the names applied."""
    files = sorted(Path(folder).glob("*.sql"))
    if not files:  # a wrong folder must fail, not look like "nothing new"
        raise FileNotFoundError(f"no .sql files in {folder}")
    applied = []
    with psycopg.connect(dsn, autocommit=True) as conn:
        conn.execute("SELECT pg_advisory_lock(%s)", (LOCK_ID,))
        conn.execute(
            "CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY,"
            " sha256 text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())"
        )
        done = dict(conn.execute("SELECT name, sha256 FROM schema_migrations").fetchall())
        missing = sorted(set(done) - {f.name for f in files})
        if missing:  # a fresh database would not get these changes
            raise RuntimeError(f"applied migrations missing from {folder}: {', '.join(missing)}")
        for file in files:
            sql = file.read_text()
            sha = hashlib.sha256(sql.encode()).hexdigest()
            if file.name in done:
                if done[file.name] != sha:  # schemas would drift between databases
                    raise RuntimeError(f"{file.name} changed after it was applied; add a new file instead")
                continue
            # shortcut: every file runs in a transaction, so CREATE INDEX CONCURRENTLY can't be used; add an opt-out when needed.
            with conn.transaction():
                conn.execute(sql)
                conn.execute("INSERT INTO schema_migrations (name, sha256) VALUES (%s, %s)", (file.name, sha))
            applied.append(file.name)
    return applied
