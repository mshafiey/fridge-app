# pattern: Config from env · 001/T2 · docs/dev/patterns.md#config-from-env
import os
import sys

from worker.migrate import migrate


def main():
    if sys.argv[1:] != ["migrate"]:
        sys.exit("usage: worker migrate")
    dsn = os.environ.get("DATABASE_URL") or sys.exit("DATABASE_URL is required")
    applied = migrate(dsn, os.environ.get("MIGRATIONS_DIR", "db/migrations"))
    print("applied:", ", ".join(applied) or "nothing new")
