# pattern: Config from env · 001/T2 · docs/dev/patterns.md#config-from-env
import os
import re
import sys

from worker.consume import run
from worker.migrate import migrate

USAGE = "usage: worker migrate | worker run"


def need(name: str) -> str:
    return os.environ.get(name) or sys.exit(f"{name} is required")


def main():
    if sys.argv[1:] not in (["migrate"], ["run"]):
        sys.exit(USAGE)
    dsn = need("DATABASE_URL")
    if sys.argv[1] == "migrate":
        applied = migrate(dsn, os.environ.get("MIGRATIONS_DIR", "db/migrations"))
        print("applied:", ", ".join(applied) or "nothing new")
        return
    prefix = need("CUSTOMER_PREFIX")
    if not re.fullmatch(r"[a-z0-9-]+", prefix):  # goes into Kafka topic and group names
        sys.exit(f"CUSTOMER_PREFIX {prefix!r}: use only a-z, 0-9 and -")
    run(dsn, prefix, need("KAFKA_BROKERS"), int(os.environ.get("HTTP_PORT", "8080")))
