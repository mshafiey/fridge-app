import os
import uuid

import psycopg
import pytest
from psycopg.conninfo import make_conninfo

URL = os.environ["DATABASE_URL"]


@pytest.fixture
def fresh_db():
    name = "test_" + uuid.uuid4().hex[:8]
    with psycopg.connect(URL, autocommit=True) as conn:
        conn.execute(f"CREATE DATABASE {name}")
    yield make_conninfo(URL, dbname=name)
    with psycopg.connect(URL, autocommit=True) as conn:
        conn.execute(f"DROP DATABASE {name} WITH (FORCE)")
