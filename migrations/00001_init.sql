-- +goose Up
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE sources (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  code           text UNIQUE NOT NULL,
  display_name   text NOT NULL,
  source_class   text NOT NULL CHECK (source_class IN ('AIRLINE_DIRECT','OTA')),
  adapter_key    text NOT NULL,
  is_enabled     boolean NOT NULL DEFAULT true,
  rate_limit_qps numeric(6,3) NOT NULL DEFAULT 0.2
);

CREATE TABLE routes (
  id     uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  origin varchar(3) NOT NULL,
  dest   varchar(3) NOT NULL,
  market text NOT NULL CHECK (market IN ('DOMESTIC','INTERNATIONAL')),
  UNIQUE (origin, dest)
);

CREATE TABLE sample_versions (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  version_tag    text UNIQUE NOT NULL,
  effective_from date NOT NULL,
  notes          text,
  created_at     timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sample_cells (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sample_version_id  uuid NOT NULL REFERENCES sample_versions(id),
  route_id           uuid NOT NULL REFERENCES routes(id),
  source_id          uuid NOT NULL REFERENCES sources(id),
  lead_days          int NOT NULL,
  lead_policy        text NOT NULL CHECK (lead_policy IN ('OFFICIAL','SUPPLEMENTAL')),
  dow                smallint NOT NULL CHECK (dow BETWEEN 0 AND 6),
  cabin              text NOT NULL DEFAULT 'ECONOMY',
  trip_type          text NOT NULL DEFAULT 'ONE_WAY',
  require_direct     boolean NOT NULL DEFAULT false,
  UNIQUE (sample_version_id, route_id, source_id, lead_days, dow)
);

CREATE TABLE route_weights (
  id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  route_id    uuid NOT NULL REFERENCES routes(id),
  weight_year int NOT NULL,
  passengers  bigint NOT NULL,
  share       numeric(12,8) NOT NULL,
  UNIQUE (route_id, weight_year)
);

CREATE TABLE collect_runs (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sample_version_id  uuid NOT NULL REFERENCES sample_versions(id),
  triggered_by       text NOT NULL,
  started_at         timestamptz NOT NULL,
  finished_at        timestamptz,
  status             text NOT NULL
);

CREATE TABLE raw_payloads (
  id             uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  collect_run_id uuid NOT NULL REFERENCES collect_runs(id),
  cell_id        uuid NOT NULL REFERENCES sample_cells(id),
  collected_at   timestamptz NOT NULL,
  http_status    int,
  content_type   text,
  sha256         char(64) NOT NULL,
  body_gzip      bytea,
  adapter_error  text
);

CREATE TABLE quotes (
  id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  collect_run_id   uuid NOT NULL REFERENCES collect_runs(id),
  cell_id          uuid NOT NULL REFERENCES sample_cells(id),
  raw_payload_id   uuid REFERENCES raw_payloads(id),
  collected_at     timestamptz NOT NULL,
  collection_date  date NOT NULL,
  departure_date   date NOT NULL,
  airline_iata     text,
  flight_key       text,
  is_direct        boolean NOT NULL,
  currency         char(3) NOT NULL DEFAULT 'INR',
  base_fare        numeric(12,2) NOT NULL,
  taxes            numeric(12,2) NOT NULL DEFAULT 0,
  fuel_surcharge   numeric(12,2) NOT NULL DEFAULT 0,
  airport_fees     numeric(12,2) NOT NULL DEFAULT 0,
  conv_fee         numeric(12,2) NOT NULL DEFAULT 0,
  all_in_cpi       numeric(12,2) NOT NULL,
  all_in_consumer  numeric(12,2) NOT NULL,
  fare_brand       text,
  refundable       boolean,
  status           text NOT NULL,
  reject_reason    text,
  reviewed_by      text,
  reviewed_at      timestamptz
);

CREATE INDEX quotes_cell_date ON quotes (cell_id, collection_date);
CREATE INDEX quotes_status_date ON quotes (status, collection_date);

CREATE TABLE compile_runs (
  id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  sample_version_id  uuid NOT NULL REFERENCES sample_versions(id),
  weight_year        int NOT NULL,
  period_date        date NOT NULL,
  frequency          text NOT NULL,
  started_at         timestamptz NOT NULL,
  finished_at        timestamptz,
  coverage_pct       numeric(5,2),
  quality_flag       text,
  notes              text
);

CREATE TABLE index_points (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  compile_run_id  uuid NOT NULL REFERENCES compile_runs(id),
  index_code      text NOT NULL,
  frequency       text NOT NULL,
  period_date     date NOT NULL,
  value           numeric(12,4) NOT NULL,
  mom_pct         numeric(8,4),
  yoy_pct         numeric(8,4),
  n_quotes        int NOT NULL,
  n_carried       int NOT NULL,
  UNIQUE (index_code, frequency, period_date, compile_run_id)
);

CREATE TABLE index_contributions (
  id              uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  index_point_id  uuid NOT NULL REFERENCES index_points(id),
  route_id        uuid NOT NULL REFERENCES routes(id),
  source_class    text,
  elementary      numeric(12,4) NOT NULL,
  weight_share    numeric(12,8) NOT NULL,
  n_quotes        int NOT NULL,
  n_carried       int NOT NULL
);

CREATE TABLE quote_lineage (
  index_point_id  uuid NOT NULL REFERENCES index_points(id),
  quote_id        uuid NOT NULL REFERENCES quotes(id),
  carried_forward boolean NOT NULL,
  PRIMARY KEY (index_point_id, quote_id)
);

CREATE TABLE audit_log (
  id        bigserial PRIMARY KEY,
  at        timestamptz NOT NULL DEFAULT now(),
  actor     text NOT NULL,
  action    text NOT NULL,
  entity    text NOT NULL,
  entity_id uuid,
  payload   jsonb
);

CREATE TABLE event_calendar (
  id   uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  date date NOT NULL,
  tag  text NOT NULL,
  note text
);

-- +goose Down
DROP TABLE IF EXISTS quote_lineage;
DROP TABLE IF EXISTS index_contributions;
DROP TABLE IF EXISTS index_points;
DROP TABLE IF EXISTS compile_runs;
DROP TABLE IF EXISTS quotes;
DROP TABLE IF EXISTS raw_payloads;
DROP TABLE IF EXISTS collect_runs;
DROP TABLE IF EXISTS event_calendar;
DROP TABLE IF EXISTS audit_log;
DROP TABLE IF EXISTS route_weights;
DROP TABLE IF EXISTS sample_cells;
DROP TABLE IF EXISTS sample_versions;
DROP TABLE IF EXISTS routes;
DROP TABLE IF EXISTS sources;
