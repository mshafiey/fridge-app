import os
import uuid
from pathlib import Path

import psycopg
import pytest
from psycopg.conninfo import make_conninfo

from worker.migrate import migrate

URL = os.environ["DATABASE_URL"]
MIGRATIONS = Path("db/migrations")


@pytest.fixture
def fresh_db():
    name = "test_" + uuid.uuid4().hex[:8]
    with psycopg.connect(URL, autocommit=True) as conn:
        conn.execute(f"CREATE DATABASE {name}")
    yield make_conninfo(URL, dbname=name)
    with psycopg.connect(URL, autocommit=True) as conn:
        conn.execute(f"DROP DATABASE {name} WITH (FORCE)")


def test_migrate_twice_creates_tables_once(fresh_db):
    assert migrate(fresh_db, MIGRATIONS) == sorted(p.name for p in MIGRATIONS.glob("*.sql"))
    assert migrate(fresh_db, MIGRATIONS) == []
    with psycopg.connect(fresh_db) as conn:
        tables = {r[0] for r in conn.execute("SELECT tablename FROM pg_tables WHERE schemaname = 'public'")}
        hypertables = conn.execute("SELECT hypertable_name FROM timescaledb_information.hypertables").fetchall()
    assert {"places", "fridges", "readings", "schema_migrations"} <= tables
    assert hypertables == [("readings",)]


def test_failed_file_leaves_nothing_behind(fresh_db, tmp_path):
    (tmp_path / "0001_bad.sql").write_text("CREATE TABLE half_done (id int); SELECT broken;")
    with pytest.raises(psycopg.Error):
        migrate(fresh_db, tmp_path)
    with psycopg.connect(fresh_db) as conn:
        assert conn.execute("SELECT to_regclass('half_done')").fetchone() == (None,)
        assert conn.execute("SELECT count(*) FROM schema_migrations").fetchone() == (0,)


def test_changed_file_is_refused(fresh_db, tmp_path):
    sql = tmp_path / "0001_a.sql"
    sql.write_text("CREATE TABLE a (id int);")
    migrate(fresh_db, tmp_path)
    sql.write_text("CREATE TABLE a (id int, extra int);")
    with pytest.raises(RuntimeError, match="changed"):
        migrate(fresh_db, tmp_path)


def test_empty_folder_fails(fresh_db, tmp_path):
    with pytest.raises(FileNotFoundError):
        migrate(fresh_db, tmp_path)


def test_missing_applied_file_is_refused(fresh_db, tmp_path):
    (tmp_path / "0001_a.sql").write_text("CREATE TABLE a (id int);")
    (tmp_path / "0002_b.sql").write_text("CREATE TABLE b (id int);")
    migrate(fresh_db, tmp_path)
    (tmp_path / "0001_a.sql").unlink()
    with pytest.raises(RuntimeError, match="missing"):
        migrate(fresh_db, tmp_path)
