import signal
import threading
import time
from datetime import datetime, timezone

import psycopg
from confluent_kafka import Consumer, KafkaException, Producer
from prometheus_client import Counter

from worker.health import serve
from worker.readings import parse
from worker.store import Sensors, insert

STORED = Counter("worker_readings_stored", "New readings saved")
DUPLICATES = Counter("worker_readings_duplicate", "Readings already saved before")
UNKNOWN = Counter("worker_readings_unknown_sensor", "Readings dropped: sensor unknown or inactive")
STUCK_AFTER = 60  # seconds without a loop turn before /healthz fails

DEAD = Counter("worker_readings_dlq", "Bad messages sent to the DLQ")


def handle(msgs, conn, sensors: Sensors, to_dlq) -> None:
    """Saves one batch: bad messages → to_dlq(msg, error), unknown sensors dropped, the rest in one insert."""
    fridges = sensors.get(conn)
    rows = []
    for msg in msgs:
        if msg.error():
            raise KafkaException(msg.error())
        try:
            r = parse(msg.value())
        except ValueError as e:
            to_dlq(msg, str(e))
            DEAD.inc()
            continue
        fridge_id = fridges.get(r["sensor_id"])
        if fridge_id is None:  # ADR-0014
            UNKNOWN.inc()
            continue
        rows.append((r["measured_at"], fridge_id, r["reading_id"], r["temperature_c"], r["humidity_pct"], r["received_at"]))
    stored = insert(conn, rows)
    STORED.inc(stored)
    DUPLICATES.inc(len(rows) - stored)


# pattern: Dead-letter channel · 001/T4 · docs/dev/patterns.md#dead-letter-channel
class DeadLetters:
    """Sends bad messages to <prefix>.readings.dlq; confirm() waits until Redpanda has them all."""

    def __init__(self, producer: Producer, topic: str):
        self.producer, self.topic, self.failed = producer, topic, []

    def send(self, msg, error: str) -> None:
        now = datetime.now(timezone.utc).isoformat()
        headers = [("error", error.encode()), ("source_topic", msg.topic().encode()), ("received_at", now.encode())]
        self.producer.produce(self.topic, msg.value(), msg.key(), headers=headers, on_delivery=self._done)

    def _done(self, err, _msg):
        if err:
            self.failed.append(err)

    def confirm(self) -> None:
        if self.producer.flush(10) or self.failed:
            raise RuntimeError(f"DLQ not confirmed: {self.failed or 'timeout'}")


# pattern: Competing consumers · 001/T4 · docs/dev/patterns.md#competing-consumers
# pattern: Save-then-confirm · 001/T4 · docs/dev/patterns.md#save-then-confirm
def run(dsn: str, prefix: str, brokers: str, port: int) -> None:
    """Reads <prefix>.readings in batches (500 messages or 200 ms) until SIGTERM.

    Offsets are committed only after the DB and the DLQ have the batch. Any error ends the
    process; the uncommitted batch is read again after the restart (at-least-once).
    """
    topic = f"{prefix}.readings"
    consumer = Consumer({
        "bootstrap.servers": brokers,
        "group.id": f"{prefix}.worker",  # group IDs are cluster-wide; customers share Redpanda
        "enable.auto.commit": False,
        "auto.offset.reset": "earliest",
    })
    producer = Producer({"bootstrap.servers": brokers, "enable.idempotence": True})
    dlq = DeadLetters(producer, f"{topic}.dlq")
    sensors = Sensors()
    stop = threading.Event()
    signal.signal(signal.SIGTERM, lambda *_: stop.set())

    progress = [time.monotonic()]

    def alive():
        # A batch stuck on the DB stops the loop; then Kubernetes should restart the pod.
        if time.monotonic() - progress[0] > STUCK_AFTER:
            return f"no progress for {STUCK_AFTER} s"

    def ready():
        try:
            with psycopg.connect(dsn, connect_timeout=2) as c:  # psycopg 3 waits at least 2 s anyway
                c.execute("SELECT 1")
            # The consumer does not auto-create topics; a missing one is an error entry, not an exception.
            err = consumer.list_topics(topic, timeout=1).topics[topic].error
        except Exception as e:  # any failure means not ready; the text goes to the probe
            return str(e)
        if err:
            return f"{topic}: {err}"

    # shortcut: one DB connection and no retry, a lost DB ends the process; add reconnect if restarts get noisy.
    with psycopg.connect(dsn, autocommit=True) as conn:
        serve(port, alive, ready)
        consumer.subscribe([topic])
        try:
            while not stop.is_set():
                progress[0] = time.monotonic()
                msgs = consumer.consume(500, timeout=0.2)
                if not msgs:
                    continue
                handle(msgs, conn, sensors, dlq.send)
                dlq.confirm()
                failed = [p for p in consumer.commit(asynchronous=False) if p.error]
                if failed:  # commit() reports per-partition errors without raising
                    raise KafkaException(failed[0].error)
        finally:
            consumer.close()
