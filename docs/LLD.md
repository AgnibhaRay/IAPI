# Low-Level Design (LLD)

**System:** India Airfare Price Index (IAPI)  
**Companion:** `docs/HLD.md`  
**Version:** 1.1  
**Date:** 28 August 2026

This document specifies modules, schemas, APIs, algorithms, jobs, and sequences so the system in the HLD can be implemented.

Go implements the API, workers, normaliser, quality service, and index engine. Python implements live airline/OTA adapters only.

---

## 1. Repository layout

```text
iapi/
  cmd/
    api/                 # Go HTTP server (chi or net/http)
    worker/              # Go: collect_all, collect_cell, compile_daily, seed
  internal/
    sample/              # sample YAML → SampleVersion
    adapter/             # SourceAdapter interface; mock + python bridge
    normaliser/
    quality/
    index/               # Jevons + Laspeyres
    store/               # pgx repositories
    http/                # handlers, JWT, CSV export
  adapters/              # Python 3.12 — Playwright/httpx live sources only
    collect.py           # CLI: cell JSON in, CollectResult JSON out
    indigo/
    ota_mock/            # optional; prefer Go mock for fixtures
  data/
    fixtures/            # 60–90 days of quotes for demo
    weights/             # dgca_city_pair_passengers.csv
    sample/              # sample_v1.yaml
  docs/
    HLD.md
    LLD.md
    METHODOLOGY.md
  web/                   # Next.js officer dashboard
  docker-compose.yml
  migrations/            # goose SQL
  go.mod
```

The Go API and index packages must not import Playwright or scrape HTML. `internal/adapter` loads `adapter_key`: `mock` stays in Go; `py:indigo` (etc.) execs `adapters/collect.py` with a 45s timeout and parses stdout JSON.

---

## 2. Canonical domain models

### 2.1 Enums

```text
Cabin          = ECONOMY
TripType       = ONE_WAY
SourceClass    = AIRLINE_DIRECT | OTA
QuoteStatus    = PENDING | ACCEPTED | REJECTED | REVIEW
LeadPolicy     = OFFICIAL | SUPPLEMENTAL
IndexCode      = AAPI-D | AAPI-I | AAPI-AIR | AAPI-OTA | AAPI-SPREAD | AAPI-M
Frequency      = DAILY | WEEKLY | MONTHLY
RejectReason   = SPEC_MISMATCH | PARSE_FAIL | CURRENCY | OUTLIER
                 | DUPLICATE | SOURCE_ERROR | PROMO_FARE | NO_DIRECT
Role           = PUBLIC | OFFICER | ADMIN
```

### 2.2 Pricing cell (unit of collection)

A cell is the CPI “item variety”. It is **not** a flight number (those change). It is:

```text
PricingCell
  sample_version_id : uuid
  origin            : char(3)     # IATA
  dest              : char(3)
  market            : DOMESTIC | INTERNATIONAL
  lead_days         : int         # 21 or 60 for official
  lead_policy       : OFFICIAL | SUPPLEMENTAL
  dow               : 0..6        # Monday=0, IST
  cabin             : ECONOMY
  trip_type         : ONE_WAY
  source_id         : fk sources
  require_direct    : bool        # true for international
```

`departure_date` is computed at collection time:

```text
departure_date = (collection_date_IST + lead_days) adjusted forward
                 so weekday(departure_date) == cell.dow
```

If `collection_date + lead_days` is not the required weekday, move **forward** 0–6 days so DOW matches. This is the BLS “fixed day of week” rule.

### 2.3 Canonical quote (adapter output)

```text
CanonicalQuote  (in-memory, then persisted)
  collected_at      : timestamptz
  cell              : PricingCell
  departure_date    : date
  airline_iata      : char(2) | char(3)
  flight_key        : str | null     # e.g. 6E-123; informational only
  is_direct         : bool
  currency          : INR
  base_fare         : numeric(12,2)
  taxes             : numeric(12,2)
  fuel_surcharge    : numeric(12,2)
  airport_fees      : numeric(12,2)
  conv_fee          : numeric(12,2)  # OTA only; 0 for airline
  all_in_cpi        : numeric(12,2)  # base+taxes+fuel+airport  EXCLUDES conv_fee
  all_in_consumer   : numeric(12,2)  # all_in_cpi + conv_fee
  fare_brand        : str | null     # "Saver", "Lite"
  refundable        : bool | null
  raw_sha256        : char(64)
```

**CPI price = `all_in_cpi`.** Convenience fee is for `AAPI-SPREAD` only.

---

## 3. Database schema

PostgreSQL 16. Money as `numeric(12,2)`. UUIDs as `uuid`. All timestamps `timestamptz`, stored in UTC, displayed IST.

### 3.1 Reference

```sql
CREATE TABLE sources (
  id            uuid PRIMARY KEY,
  code          text UNIQUE NOT NULL,      -- 'indigo', 'airindia', 'mmt', 'mock'
  display_name  text NOT NULL,
  source_class  text NOT NULL CHECK (source_class IN ('AIRLINE_DIRECT','OTA')),
  adapter_key   text NOT NULL,             -- python entry point
  is_enabled    boolean NOT NULL DEFAULT true,
  rate_limit_qps numeric(6,3) NOT NULL DEFAULT 0.2
);

CREATE TABLE routes (
  id         uuid PRIMARY KEY,
  origin     char(3) NOT NULL,
  dest       char(3) NOT NULL,
  market     text NOT NULL CHECK (market IN ('DOMESTIC','INTERNATIONAL')),
  UNIQUE (origin, dest)
);

CREATE TABLE sample_versions (
  id           uuid PRIMARY KEY,
  version_tag  text UNIQUE NOT NULL,       -- 'v1.0'
  effective_from date NOT NULL,
  notes        text,
  created_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sample_cells (
  id                 uuid PRIMARY KEY,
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
  id          uuid PRIMARY KEY,
  route_id    uuid NOT NULL REFERENCES routes(id),
  weight_year int NOT NULL,
  passengers  bigint NOT NULL,             -- DGCA both directions or directional — pick one and document
  share       numeric(12,8) NOT NULL,      -- passengers / sum(passengers) in market
  UNIQUE (route_id, weight_year)
);
```

**Weight convention:** for domestic, `passengers` = sum of both directions on the city-pair for the weight year (DGCA). Index is compiled on **directional** quotes (DEL→BOM and BOM→DEL are separate routes if both are in sample). If only one direction is sampled, use that direction’s DGCA count.

### 3.2 Collection (immutable)

```sql
CREATE TABLE collect_runs (
  id              uuid PRIMARY KEY,
  sample_version_id uuid NOT NULL REFERENCES sample_versions(id),
  triggered_by    text NOT NULL,           -- 'scheduler' | 'officer' | 'seed'
  started_at      timestamptz NOT NULL,
  finished_at     timestamptz,
  status          text NOT NULL            -- RUNNING | SUCCESS | PARTIAL | FAILED
);

CREATE TABLE raw_payloads (
  id           uuid PRIMARY KEY,
  collect_run_id uuid NOT NULL REFERENCES collect_runs(id),
  cell_id      uuid NOT NULL REFERENCES sample_cells(id),
  collected_at timestamptz NOT NULL,
  http_status  int,
  content_type text,
  sha256       char(64) NOT NULL,
  body_gzip    bytea,                      -- nullable if store-on-disk
  adapter_error text
);

CREATE TABLE quotes (
  id               uuid PRIMARY KEY,
  collect_run_id   uuid NOT NULL REFERENCES collect_runs(id),
  cell_id          uuid NOT NULL REFERENCES sample_cells(id),
  raw_payload_id   uuid REFERENCES raw_payloads(id),
  collected_at     timestamptz NOT NULL,
  collection_date  date NOT NULL,          -- IST calendar date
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
```

**Never UPDATE fare fields.** Status/review columns may change. A re-fetch is a new row.

### 3.3 Compilation

```sql
CREATE TABLE compile_runs (
  id                 uuid PRIMARY KEY,
  sample_version_id  uuid NOT NULL REFERENCES sample_versions(id),
  weight_year        int NOT NULL,
  period_date        date NOT NULL,        -- the index date (IST)
  frequency          text NOT NULL,
  started_at         timestamptz NOT NULL,
  finished_at        timestamptz,
  coverage_pct       numeric(5,2),
  quality_flag       text,                 -- OK | LOW_COVERAGE | BASE_INCOMPLETE
  notes              text
);

CREATE TABLE index_points (
  id              uuid PRIMARY KEY,
  compile_run_id  uuid NOT NULL REFERENCES compile_runs(id),
  index_code      text NOT NULL,
  frequency       text NOT NULL,
  period_date     date NOT NULL,
  value           numeric(12,4) NOT NULL,  -- index level, base=100
  mom_pct         numeric(8,4),
  yoy_pct         numeric(8,4),
  n_quotes        int NOT NULL,
  n_carried       int NOT NULL,
  UNIQUE (index_code, frequency, period_date, compile_run_id)
);

CREATE TABLE index_contributions (
  id              uuid PRIMARY KEY,
  index_point_id  uuid NOT NULL REFERENCES index_points(id),
  route_id        uuid NOT NULL REFERENCES routes(id),
  source_class    text,
  elementary      numeric(12,4) NOT NULL,
  weight_share    numeric(12,8) NOT NULL,
  n_quotes        int NOT NULL,
  n_carried       int NOT NULL
);

CREATE TABLE quote_lineage (
  index_point_id uuid NOT NULL REFERENCES index_points(id),
  quote_id       uuid NOT NULL REFERENCES quotes(id),
  carried_forward boolean NOT NULL,
  PRIMARY KEY (index_point_id, quote_id)
);
```

`quote_lineage` is what makes “click an index point → see quotes” work.

### 3.4 Ops

```sql
CREATE TABLE audit_log (
  id          bigserial PRIMARY KEY,
  at          timestamptz NOT NULL DEFAULT now(),
  actor       text NOT NULL,
  action      text NOT NULL,
  entity      text NOT NULL,
  entity_id   uuid,
  payload     jsonb
);

CREATE TABLE event_calendar (
  id          uuid PRIMARY KEY,
  date        date NOT NULL,
  tag         text NOT NULL,               -- 'DIWALI','HOLI','CYCLONE',...
  note        text
);
```

---

## 4. Adapter interface

Go owns the interface. Live sources implement it as a Python CLI that prints the same JSON.

```go
type CollectResult struct {
    Quotes     []CanonicalQuote `json:"quotes"`
    RawBytes   []byte           `json:"raw_b64"` // or omit; worker stores stdin/stdout separately
    HTTPStatus *int             `json:"http_status"`
    Error      *string          `json:"error"` // e.g. NO_INVENTORY — do not panic on empty flights
}

type SourceAdapter interface {
    Collect(ctx context.Context, cell PricingCell, departure time.Time, collectedAt time.Time) (CollectResult, error)
}
```

Python live adapter:

```text
python adapters/collect.py --source indigo --cell '<json>' --departure 2026-09-18
# stdout: CollectResult JSON  (quotes already vendor-parsed; Go still runs normaliser + quality)
```

`sources.adapter_key` examples: `mock`, `py:indigo`, `py:mmt`, `gds:amadeus`.

**Selection rule inside adapter (after parse):**

1. Filter cabin=economy, adult, one-way, currency convertible to INR.
2. If `require_direct`, drop connecting.
3. Drop promo / student / defence if detectable.
4. Keep the **minimum `all_in_cpi`**.
5. If two airlines remain (OTA), still keep **one quote per airline** for Jevons over airlines, **or** keep only the cheapest on the OTA — see compile rule below.

**Compile rule (locked):**  
For an OTA cell, store **one quote per airline** that the OTA returns (top 3 airlines by lowest fare). Elementary Jevons is over airlines on that route. If an adapter can only return the OTA’s single cheapest, Jevons n=1 for that cell; document it.

**Mock adapter:** Go reads `data/fixtures/quotes.csv` keyed by `(origin, dest, collection_date, lead_days, source_code)`. Used for local and for SIH index charts.

**Rate limiter:** token bucket per `source_id` using Redis `INCR` + TTL. Default 0.2 qps. On 429/403, exponential backoff 2^n seconds, max 3 retries, then `SOURCE_ERROR`.

---

## 5. Normaliser

Input: adapter-specific dict. Output: `CanonicalQuote`.

Rules:

| Field | Rule |
|---|---|
| Currency | If not INR, convert with RBI reference rate table `fx_rates(date, ccy)`; if missing, reject `CURRENCY` |
| `all_in_cpi` | `base + taxes + fuel + airport` (missing parts = 0) |
| `conv_fee` | OTA convenience / booking fee only. Airline = 0 |
| `all_in_consumer` | `all_in_cpi + conv_fee` |
| Rounding | Banker’s round to 2 decimals **after** sum |
| Spec | Origin/dest/cabin/trip must match cell or `SPEC_MISMATCH` |

Identity check: `all_in_cpi + conv_fee == all_in_consumer` (±0.05). Else reject `PARSE_FAIL`.

---

## 6. Quality service

Run in-process after normalise, before insert with final status.

```text
function quality(quote, cell, history[30d accepted for this cell]):
  if quote fails spec           → REJECTED SPEC_MISMATCH
  if not is_direct and required → REJECTED NO_DIRECT
  if fare_brand in PROMO_LIST   → REJECTED PROMO_FARE
  if all_in_cpi <= 0            → REJECTED PARSE_FAIL
  if duplicate same run+cell+airline+all_in → REJECTED DUPLICATE
  if history.length >= 8:
       q1, q3 = quartiles(history.all_in_cpi)
       if quote.all_in_cpi > q3 + 3*(q3-q1) OR < q1 - 3*(q3-q1):
            if event_calendar.has(collection_date): status = REVIEW
            else: status = REVIEW   # officer, not auto-drop
       if quote.all_in_cpi > 3.0 * median(history):
            status = REVIEW
  else:
       status = ACCEPTED
  return status
```

Outliers default to **REVIEW**, not auto-reject, so a real festival spike is not deleted. Compile uses **ACCEPTED only**. Officers can ACCEPT a REVIEW quote; that writes `audit_log`.

---

## 7. Index engine (algorithms)

### 7.1 Resolve quote for a cell on date t

```text
function quote_for(cell, t):
  q = latest ACCEPTED quote where cell_id=cell and collection_date=t
  if q: return q, carried=false
  q = latest ACCEPTED quote where cell_id=cell and collection_date < t
      order by collection_date desc
  if q: return q, carried=true
  return null, _                    # cell missing
```

Carry-forward is **capped at 7 days**. Beyond that the cell is missing (not in Jevons product).

### 7.2 Elementary Jevons (route r, source_class s, date t)

Let \(S\) be official cells (`lead_policy=OFFICIAL`) for route r and sources in class s.

```text
function jevons(r, s, t, base_date):
  relatives = []
  for cell in S:
    pt, c1 = quote_for(cell, t)
    p0, c0 = quote_for(cell, base_date)
    if pt and p0 and p0.all_in_cpi > 0:
       relatives.append(pt.all_in_cpi / p0.all_in_cpi)
  if relatives is empty: return null
  g = geometric_mean(relatives)     # exp(mean(log(x)))
  return 100 * g
```

Use `all_in_cpi` for AAPI-D / AAPI-I / AAPI-AIR / AAPI-OTA.  
For **AAPI-SPREAD** rupee measure (optional companion, not an index):

```text
median_over_matched_cells (all_in_consumer_OTA - all_in_cpi_AIRLINE)
```

Index form of spread:

```text
AAPI-SPREAD_t = 100 * (I_OTA_t / I_AIR_t)
```

so 100 = same movement; >100 OTA rising faster.

### 7.3 Laspeyres aggregate

```text
function laspeyres(market, t, index_code):
  # market = DOMESTIC for AAPI-D, INTERNATIONAL for AAPI-I
  # For AAPI-D combined: per route P_r = geometric_mean(jevons(r,AIR), jevons(r,OTA))
  #   if one class missing, use the one that exists (and flag)
  num = den = 0
  for route in sample where route.market == market:
    P_t = price_level(route, t, index_code)      # jevons or geo-mean of classes
    P_0 = price_level(route, base_date, index_code)
    w   = route_weights.share for route          # already within-market
    if P_t is null or P_0 is null: skip
    num += w * P_t
    den += w * P_0
  if den == 0: return null
  return 100 * num / den
```

**Note:** Jevons already returns an index (base 100). Laspeyres should use **price levels**, not mixed units.

Cleaner implementation:

- Store **current-period average price** per route as geometric mean of cell prices (Dutot is wrong here).
- Or: Laspeyres on **elementary indices** with weights:

```text
I_t = 100 * sum(w_r * (I_r,t / 100)) / sum(w_r)
```

since \(I_{r,0}=100\) for all r, this **is** Laspeyres on the elementary indices. Use this. Skip routes with null \(I_{r,t}\); **renormalise remaining weights** to sum to 1 that day, and set `quality_flag=LOW_COVERAGE` if dropped weight share > 15%.

### 7.4 Frequencies

| Frequency | `period_date` | Rule |
|---|---|---|
| DAILY | that IST date | Section 7.3 |
| WEEKLY | Monday of ISO week | geometric mean of daily index values present |
| MONTHLY (`AAPI-M`) | first of month | arithmetic mean of daily `AAPI-D` (CPI overlay) |

MoM: vs previous month’s `AAPI-M`. YoY: vs same month previous year if present.

### 7.5 Coverage

```text
coverage_pct = 100 * n_cells_with_quote(incl carry) / n_official_cells
if coverage_pct < 85: quality_flag = LOW_COVERAGE
```

### 7.6 Base date

Config `IAPI_BASE_DATE` (e.g. first date with coverage ≥ 85%). All elementary relatives use this date. Changing base requires a new `compile_runs` note and a linking factor:

```text
link = I_newbase_on_overlap / 100
```

Do not rewrite history in place; publish a new series version.

### 7.7 Numerical stability

Use `math` (log-mean of relatives). Reject relative ≤ 0. Index stored `numeric(12,4)`.

---

## 8. Jobs

### 8.1 `job.collect_all`

**Trigger:** cron `0 */6 * * *` Asia/Kolkata (official cells). Supplemental lead times: `0 4 * * *`.

```text
run = insert collect_runs RUNNING
cells = sample_cells where sample_version = current
for cell in cells:
  enqueue collect_cell(run.id, cell.id)  # fair round-robin by source_id
on all done: run.status = SUCCESS | PARTIAL
```

### 8.2 `job.collect_cell`

```text
departure = compute_departure(today_IST, cell.lead_days, cell.dow)
adapter = load(cell.source.adapter_key)
result = adapter.collect(cell, departure, now)
store raw_payloads
if result.error and not result.quotes:
     insert quote-less raw row; audit SOURCE_ERROR; return
for each canonical quote:
     normalise → quality → INSERT quotes
```

Timeout: 45s per cell. Idempotency key: `(collect_run_id, cell_id)` — second call no-ops if raw_payload exists.

### 8.3 `job.compile_daily`

**Trigger:** `30 0 * * *` Asia/Kolkata (after last collect of previous day), and after seed.

```text
t = yesterday_IST          # compile complete days only
run = insert compile_runs
for code in [AAPI-AIR, AAPI-OTA, AAPI-D, AAPI-I, AAPI-SPREAD]:
  compute index + contributions + lineage
insert AAPI-M if t is last day of month (or compute monthly every day for MTD, mark provisional)
run.coverage_pct = ...
```

Monthly lock: on day 1, freeze previous month `AAPI-M` with `notes='final'`.

### 8.4 `job.seed_fixtures`

Loads CSV → quotes with `triggered_by='seed'`, status ACCEPTED, then `compile_daily` for each date in range. Demo path.

---

## 9. API contracts

Base: `/v1`. **v1 auth:** when `IAPI_OFFICER_KEY` is set, write/officer routes require `X-Officer-Key` or `Authorization: Bearer <key>`. If the env is unset, those routes stay open (local and CI). JWT roles (`public` / `officer` / `admin`) are deferred.  
Implemented in **Go** (`cmd/api`). This section is the HTTP contract (OpenAPI can be generated from it later).

### 9.1 Auth

| Endpoint | Role | Notes |
|---|---|---|
| *(v1)* shared officer key | write routes | `/v1/collect/live`, `POST /v1/quotes/{id}/review`, `POST /v1/admin/compile` |
| `POST /v1/auth/login` | — | deferred (JWT) |
| `GET /v1/me` | any | deferred (JWT) |

### 9.2 Sample and metadata

`GET /v1/sample/current` → version tag, cells count, routes, sources.

`GET /v1/methodology` → static JSON: lead times, formulae names, base date, weight year.

### 9.3 Indices

`GET /v1/indices?code=AAPI-D&frequency=DAILY&from=2026-06-01&to=2026-08-27`

```json
{
  "code": "AAPI-D",
  "frequency": "DAILY",
  "base_date": "2026-06-01",
  "quality_flag": "OK",
  "points": [
    { "date": "2026-08-26", "value": 118.4321, "mom_pct": null, "yoy_pct": null, "n_quotes": 412, "n_carried": 18 }
  ]
}
```

`GET /v1/indices/{code}/contributions?date=2026-08-26`  
→ per-route elementary, weight, n_quotes (officer+).

`GET /v1/indices/{code}/quotes?date=2026-08-26`  
→ lineage list (officer+).

### 9.4 Quotes

`GET /v1/quotes?origin=DEL&dest=BOM&date=2026-08-26&status=ACCEPTED`

`POST /v1/quotes/{id}/review` body `{ "decision": "ACCEPT"|"REJECT", "note": "..." }`  
officer+, writes audit_log, does **not** auto-recompile (admin triggers compile or wait for nightly).

`POST /v1/collect/cells/{cell_id}`  
officer+: enqueue one cell, return `collect_run_id`.

### 9.5 Export

`GET /v1/exports/cpi-airfare.csv?month=2026-08`

```text
item_code,item_name,sector,period,index,inflation_mom,inflation_yoy,coverage_pct,quality_flag,sample_version
07321,Airfare domestic,U,2026-08,117.2500,2.14,,96.2,OK,v1.0
```

`item_code` is a **placeholder** mapped in methodology notes; PSD can remap.

### 9.6 Admin

`GET /v1/admin/runs` collect + compile  
`POST /v1/admin/compile` `{ "date": "2026-08-26" }`  
`GET /v1/admin/health` adapters last success, redis, db

### 9.7 Errors

```json
{ "error": { "code": "CELL_NOT_FOUND", "message": "..." } }
```

HTTP 400 validation, 401/403 auth, 404, 409 compile already running, 429 rate limit.

---

## 10. Dashboard screens (LLD)

| Route | Role | Contents |
|---|---|---|
| `/` | public | National AAPI-D sparkline, AAPI-I, last monthly AAPI-M, methodology footnote |
| `/compare` | public | Overlay AAPI-M vs uploaded MoSPI CPI airfare (CSV) |
| `/routes` | officer | Heatmap of elementary indices; click → quotes |
| `/spread` | officer | OTA vs airline matched cells |
| `/quotes` | officer | Filterable grid, REVIEW queue, re-fetch |
| `/compile` | admin | Run history, coverage, lineage download |
| `/sample` | admin | Current sample YAML rendered |

UI copy uses **“Price Statistics Division”**, not “book cheap flights”.

Every chart footer: `Jevons elementary, Laspeyres aggregate, DGCA {year} weights, base {date}=100, CPI price excludes OTA convenience fee.`

---

## 11. Sequence diagrams

### 11.1 Scheduled collection

```mermaid
sequenceDiagram
  participant Cron
  participant API
  participant Redis
  participant Worker
  participant Adapter
  participant PG

  Cron->>API: enqueue collect_all
  API->>PG: insert collect_runs
  API->>Redis: N × collect_cell
  Worker->>PG: load cell + source
  Worker->>Adapter: collect(cell, departure)
  Adapter-->>Worker: raw + quotes
  Worker->>PG: raw_payloads + quotes (quality)
  Worker->>PG: audit_log
```

### 11.2 Daily compile

```mermaid
sequenceDiagram
  participant Cron
  participant Engine
  participant PG
  participant API

  Cron->>Engine: compile_daily(yesterday)
  Engine->>PG: official cells + accepted quotes
  Engine->>Engine: quote_for / Jevons / Laspeyres
  Engine->>PG: compile_runs, index_points, contributions, lineage
  API->>PG: GET /v1/indices
```

### 11.3 Officer exception

```mermaid
sequenceDiagram
  participant Officer
  participant UI
  participant API
  participant Worker
  participant PG

  Officer->>UI: open REVIEW quote
  UI->>API: POST /quotes/id/review ACCEPT
  API->>PG: status=ACCEPTED, audit
  Officer->>UI: Recompile date
  UI->>API: POST /admin/compile
  API->>Worker: compile_daily(date)
  Worker->>PG: new compile_run (history preserved)
```

---

## 12. Sample file format

`data/sample/sample_v1.yaml`

```yaml
version_tag: v1.0
effective_from: 2026-06-01
weight_year: 2025
official_lead:
  DOMESTIC: 21
  INTERNATIONAL: 60
sources: [indigo, airindia, mock_ota]
routes:
  - { origin: DEL, dest: BOM, market: DOMESTIC, dow: [1, 3] }  # Tue, Thu
  - { origin: DEL, dest: DXB, market: INTERNATIONAL, dow: [2], direct: true }
supplemental_lead_days: [7, 14, 30]
```

Expansion: cartesian product of route × source × official lead × each listed dow. Supplemental cells generated the same way with extra lead days (compile **excludes** them from AAPI-D/I; they are research tables only).

---

## 13. Fixture CSV

`data/fixtures/quotes.csv`

```text
collection_date,origin,dest,source_code,airline_iata,lead_days,dow,all_in_cpi,conv_fee,is_direct
2026-06-01,DEL,BOM,indigo,6E,21,1,6120.00,0,true
2026-06-01,DEL,BOM,mock_ota,6E,21,1,6120.00,299.00,true
```

Seeder maps `source_code` → `sources.id`, finds `sample_cells`, inserts ACCEPTED quotes. Include a Diwali week (e.g. 2026-11-08) with +40–80% to demo spikes.

---

## 14. Configuration

Environment (no secrets in repo):

```text
DATABASE_URL=
REDIS_URL=
JWT_SECRET=
IAPI_BASE_DATE=2026-06-01
IAPI_WEIGHT_YEAR=2025
IAPI_SAMPLE_TAG=v1.0
IAPI_ENV=local|demo|staging
COLLECT_TIMEOUT_SEC=45
CARRY_FORWARD_DAYS=7
COVERAGE_WARN_PCT=85
```

Feature flags: `ENABLE_LIVE_ADAPTERS=false` in local (mock only).

---

## 15. Error and retry matrix

| Event | Behaviour |
|---|---|
| Adapter timeout | retry 3×, then raw_payload with error, no quote |
| Parse fail | REJECTED PARSE_FAIL, payload kept |
| Empty inventory | no quote, cell missing → carry-forward at compile |
| Redis down | collect_all fails fast; API read-only still works |
| Compile while collect running | allowed; compile uses only ACCEPTED as of start snapshot (`SELECT ... WHERE collected_at < compile.started_at`) |
| Two compile_runs same day | allowed; dashboard reads **latest** SUCCESS run; previous kept for audit |

---

## 16. Testing (minimum)

| Test | Assert |
|---|---|
| `TestDepartureDOW` | 21-day + Tuesday always Tuesday |
| `TestCPIExcludesConvFee` | all_in_cpi + conv_fee = consumer |
| `TestJevonsTwoCells` | prices 100→110 and 100→121 → index 100×sqrt(1.1×1.21) |
| `TestLaspeyresRenorm` | dropped route renormalises weights |
| `TestCarryForwardCap` | day 8 missing → cell excluded |
| `TestLineage` | index_point quotes match engine set |
| `TestIdempotentCollect` | second collect_cell same run no duplicate quotes |
| `TestRBAC` | PUBLIC cannot GET /quotes |

---

## 17. Implementation order (build sequence)

1. Schema + goose migrations + sample YAML loader (Go)  
2. Go mock adapter + seeder + fixture (Diwali included)  
3. Index engine + `go test` (this is the product)  
4. Go HTTP `/v1/indices` + CSV export  
5. Dashboard: national chart + methodology footer  
6. Quality + REVIEW queue  
7. One live Python adapter (optional, demo-only)  
8. Officer collect-one-cell + lineage drill-down  
9. PPT: spec, formula, DGCA weights, CPI overlay  

Do not start with a second OTA scraper. A correct index on mock data beats a broken live scrape.

---

## 18. Mapping LLD → HLD components

| HLD component | LLD location |
|---|---|
| Sample manager | `sample_versions`, `sample_cells`, YAML |
| Source adapters | `internal/adapter` (Go interface + mock); `adapters/` (Python CLI) |
| Normaliser | Section 5 |
| Quality service | Section 6 |
| Quote store | `quotes`, `raw_payloads` |
| Weight service | `route_weights` |
| Index engine | Section 7 |
| Job scheduler | Section 8 |
| API | Section 9 |
| Dashboard | Section 10 |
| Audit | `audit_log`, `quote_lineage` |
