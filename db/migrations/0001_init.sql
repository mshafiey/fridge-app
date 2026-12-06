-- pattern: Versioned migrations · 001/T2 · docs/dev/patterns.md#versioned-migrations
-- In production an admin creates the extension once per customer database;
-- IF NOT EXISTS then needs no extra rights.
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE places (
  id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  name    text NOT NULL,
  address text,
  lat     double precision,
  lng     double precision
);

CREATE TABLE fridges (
  id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  place_id  bigint NOT NULL REFERENCES places (id),
  name      text NOT NULL,
  brand     text,
  model     text,
  sensor_id text NOT NULL UNIQUE,
  min_c     numeric(4, 1) NOT NULL,
  max_c     numeric(4, 1) NOT NULL,
  active    boolean NOT NULL DEFAULT true,
  CHECK (min_c < max_c)
);

-- Timescale needs the time column in every unique key, so it is part of the primary key.
CREATE TABLE readings (
  measured_at   timestamptz NOT NULL,
  fridge_id     bigint NOT NULL REFERENCES fridges (id),
  reading_id    uuid NOT NULL,
  temperature_c real NOT NULL,
  humidity_pct  real NOT NULL,
  received_at   timestamptz NOT NULL,
  stored_at     timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (reading_id, measured_at)
);
SELECT create_hypertable('readings', by_range('measured_at', INTERVAL '1 day'));
CREATE INDEX ON readings (fridge_id, measured_at DESC);
