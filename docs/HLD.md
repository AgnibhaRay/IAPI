# High-Level Design (HLD)

**System:** India Airfare Price Index (IAPI)  
**Problem:** SIH26056 — Real-time Airfare Price Index for India (airline + OTA fares) to augment CPI  
**Sponsor:** Ministry of Statistics and Programme Implementation (MoSPI), Price Statistics Division  
**Version:** 1.1  
**Date:** 28 August 2026

---

## 1. Purpose

IAPI is an official-statistics pipeline that:

1. Collects comparable airfare quotes from **airline websites** and **online travel aggregators (OTAs)**.
2. Normalises them to a **fixed CPI product specification**.
3. Computes a **daily / weekly / monthly Airfare Price Index** using CPI-compatible formulae.
4. Exposes the index, raw quotes, and audit trail to MoSPI officers so the series can **augment** (not replace) the CPI 2024 airfare item.

This is a **price index system**, not a fare-comparison or booking product.

---

## 2. Problem context (what MoSPI already does)

CPI 2024 (base 2024 = 100) already includes domestic and international airfares:

| Rule | Current official practice |
|---|---|
| Source | Well-known online platforms |
| Domestic lead time | 21 days before departure |
| International lead time | 60 days before departure |
| Route sample | Popular routes identified by DGCA |
| Collection | State Regional Offices, largely manual |
| Index family | Young / modified Laspeyres |

**Gap:** fares change intra-day. A once-a-month manual quote cannot represent the price households actually pay, and it is not auditable at scale.

**IAPI fills that gap** with high-frequency, specification-locked, source-tagged quotes and a monthly roll-up that can sit next to the official CPI airfare sub-index.

---

## 3. Goals and non-goals

### 3.1 Goals

- Automate collection of airline-direct and OTA fares for a DGCA-weighted route sample.
- Keep the priced “item” stable month to month (same route, cabin, lead time, day-of-week).
- Publish **AAPI-D** (domestic), **AAPI-I** (international direct), **AAPI-Spread** (OTA − airline).
- Produce a **monthly CPI-comparable series** plus a daily nowcast.
- Provide a statistician/enumerator UI: validation, outliers, CSV/API export, full audit trail.
- Be deployable as a MoSPI-internal system (roles, logs, no public PII).

### 3.2 Non-goals

- Ticket booking, payments, or seat inventory.
- Replacing the official CPI compilation process.
- Scraping every OTA at production scale (prototype collectors only; production path is airline/GDS APIs).
- Consumer “when to book” recommendations as the primary product.

---

## 4. Users and use cases

| Actor | Needs |
|---|---|
| **PSD officer / statistician** | Monthly index, methodology metadata, download in CPI-like CSV, compare vs official print |
| **Price enumerator / supervisor** | Quote-level grid, fail reasons, re-fetch a cell, approve/reject outliers |
| **System admin** | Source health, job runs, collector failures, rate limits |
| **Public / researcher (optional)** | Aggregated index only — no live OTA dumps |

Primary use cases:

1. **Scheduled collection** — every N hours, pull quotes for the locked sample.
2. **On-demand collection** — officer re-prices one cell (route × lead time × source).
3. **Index compilation** — recompute elementary and aggregate indices.
4. **Validation** — flag missing prices, outliers, spec drift.
5. **Dissemination** — dashboard + API + CPI ingest CSV.
6. **Audit** — reconstruct any published index point from raw quotes.

---

## 5. System context

```mermaid
flowchart LR
  subgraph External["External systems"]
    AL["Airline sites / APIs"]
    OTA["OTA portals"]
    DGCA["DGCA city-pair traffic"]
    MOSPI["MoSPI CPI / eSankhyiki"]
    GDS["GDS / test APIs\n(Amadeus sandbox)"]
  end

  subgraph IAPI["IAPI platform"]
    COL["Collection layer"]
    IDX["Index engine"]
    API["API + RBAC"]
    UI["Officer dashboard"]
  end

  AL --> COL
  OTA --> COL
  GDS --> COL
  DGCA --> IDX
  MOSPI --> UI
  COL --> IDX
  IDX --> API
  API --> UI
  API -->|"CPI-ingest CSV"| MOSPI
```

IAPI **does not write into** the official CPI database. It produces a file/API that PSD can ingest or use as a high-frequency check.

---

## 6. Logical architecture

Four layers. Each collector is an **adapter** that emits the same quote schema. The **Go** index engine never talks to websites. Live airline/OTA adapters run in **Python** and return canonical JSON; mock collection can stay in Go.

```mermaid
flowchart TB
  subgraph L1["1. Collection"]
    SCH["Scheduler / job queue"]
    AD["Source adapters\nairline | ota | gds | mock"]
    RL["Rate limiter + robots policy"]
  end

  subgraph L2["2. Normalisation & quality"]
    MAP["Spec mapper"]
    VAL["Validator"]
    OUT["Outlier / missing-price rules"]
  end

  subgraph L3["3. Storage"]
    RAW["raw_payloads"]
    Q["quotes"]
    W["weights"]
    I["index_series"]
    A["audit_log"]
  end

  subgraph L4["4. Compilation & access"]
    JE["Jevons elementary indices"]
    LA["Laspeyres aggregates"]
    REST["REST API"]
    DASH["Dashboard"]
    EXP["CPI CSV exporter"]
  end

  SCH --> AD --> RL --> MAP --> VAL --> OUT
  OUT --> RAW
  OUT --> Q
  W --> LA
  Q --> JE --> LA --> I
  I --> REST
  Q --> REST
  REST --> DASH
  REST --> EXP
  AD --> A
  VAL --> A
```

---

## 7. Component view

| Component | Responsibility |
|---|---|
| **Sample manager** | Locked CPI sample: routes, lead times, days-of-week, cabin, trip type. Versioned. |
| **Job scheduler** | Cron + on-demand. Enqueues `CollectCell` and `CompileIndex` jobs. |
| **Source adapters** | One module per airline/OTA/GDS/mock. Isolate HTML/API breakage. Live scrapers in Python; Go calls them. Mock adapter in Go. |
| **Normaliser** | Map vendor JSON/HTML → canonical quote. Split convenience fee. INR. |
| **Quality service** | Spec match, completeness, outlier, duplicate, currency, cabin checks. |
| **Quote store** | Immutable quotes + raw payload hash. Never overwrite; new collection = new row. |
| **Weight service** | Load DGCA passengers (and optional HCES shares) into `w_r`. |
| **Index engine** | Jevons (route × source) then Laspeyres (national / domestic / intl). |
| **Alert service** | Spike vs 30-day baseline; collector down; sample coverage below threshold. |
| **API gateway** | AuthN/AuthZ, pagination, export. |
| **Dashboard** | Public (aggregate) vs officer (quotes + audit) vs admin (jobs). |
| **Audit / lineage** | Who collected what, which sample version, which quotes entered which index point. |

---

## 8. End-to-end data flow

```text
1. Scheduler expands Sample vN → list of pricing cells
     cell = (origin, dest, lead_days, dow, cabin, trip, source_id)

2. Worker calls adapter.collect(cell)
     → raw payload stored (gzip + sha256)
     → canonical quote inserted (status = pending)

3. Quality service
     pass  → status = accepted
     fail  → status = rejected + reason_code
     suspect → status = review (enumerator)

4. Missing-price rule (compile time)
     if no accepted quote for cell today → carry-forward last accepted
     flag carried_forward = true

5. Index engine (daily 00:30 IST)
     elementary Jevons per (route, source_class)
     Laspeyres using DGCA weights
     write index_series (daily, weekly, monthly)

6. Dissemination
     dashboard refresh
     /v1/indices and /v1/exports/cpi-airfare.csv
```

---

## 9. Product specification (the “CPI item”)

Every quote prices the **same consumer product**. If the spec changes, it is a new sample version, not a silent mix.

| Dimension | Domestic | International |
|---|---|---|
| Trip | One-way | One-way, **direct** only |
| Cabin | Economy, adult, Indian resident | Same |
| Lead time (official cell) | **21 days** | **60 days** |
| Extra cells (optional) | 7, 14, 30 | 30, 90 |
| Day of week | Fixed per cell (rotate across sample) | Same |
| Price | All-in: base + taxes + fuel + airport | Same |
| OTA fee | Stored separately; **not** in CPI price | Same |
| Exclusions | Student, defence, corporate, promo codes | Same |

**Starter sample (demo-complete, statistically defensible):**

- Domestic: DEL–BOM, DEL–BLR, BOM–BLR, DEL–HYD, DEL–CCU, DEL–MAA, BOM–MAA, BLR–HYD + 1–2 RCS/UDAN routes.
- International: DEL–DXB, BOM–DXB, DEL–SIN, BOM–LHR, DEL–BKK.

Weights from DGCA city-pair passengers. Top metro routes dominate traffic; a 15–25 route sample is enough for SIH and a MoSPI pilot.

---

## 10. Index methodology (logical)

Aligned with ILO/CPI Manual 2020 and India’s Young/modified Laspeyres CPI.

**Elementary aggregate** (no expenditure weights below route): **Jevons**

\[
I_{r,s,t} = 100 \times \prod_{i \in r,s} \left(\frac{p_{i,t}}{p_{i,0}}\right)^{1/n}
\]

\(i\) = pricing cell (airline × lead time × dow) inside route \(r\), source class \(s\) (`airline_direct` | `ota`).

**Higher-level aggregate:** **Laspeyres**

\[
I_{t} = 100 \times \frac{\sum_r w_r \cdot P_{r,t}}{\sum_r w_r \cdot P_{r,0}}
\]

\(P_{r,t}\) = Jevons level (or geometric mean of airline + OTA elementary indices).  
\(w_r\) = DGCA passengers on city-pair \(r\) in the weight reference year.

**Published series**

| Code | Series |
|---|---|
| `AAPI-D` | Domestic, combined sources |
| `AAPI-I` | International direct |
| `AAPI-AIR` | Airline-direct only |
| `AAPI-OTA` | OTA only |
| `AAPI-SPREAD` | \(I_{OTA}/I_{AIR}\) or rupee spread on matched cells |
| `AAPI-M` | Calendar-month average of daily `AAPI-D` (CPI overlay) |

**Base:** first full 30 collection days = 100, or 2024 = 100 if backfilled.

**Missing prices:** carry forward last accepted quote; never impute a model fare into the official series.

**Outliers:** flag if quote is outside 3×IQR of the cell’s 30-day window, or day-on-day > +200% unless an event tag exists (festival, disruption). Flagged quotes stay out of compilation until an officer accepts them.

---

## 11. Technology stack (target)

Go owns the API, jobs, and index engine. Python is only for live Playwright/httpx adapters.

| Layer | Choice | Why |
|---|---|---|
| API, jobs, index engine | Go 1.23+ (`net/http` or chi, pgx) | Single binary, cheap workers, typed compile path |
| Live collectors | Python 3.12, Playwright, httpx | Fast adapter writing for messy airline/OTA pages |
| Mock collector | Go | Demo fixtures without Playwright |
| Queue | Redis + asynq (or Redis + goroutine workers) | Scheduled collect/compile, retry, rate limits |
| DB | PostgreSQL 16 | Quotes, weights, indices, audit |
| Cache | Redis | Job locks, rate limits |
| Frontend | Next.js (React) | Officer dashboard |
| Auth | JWT + role claims | `public`, `officer`, `admin` |
| Migrations | goose | SQL migrations next to Go |
| Packaging | Docker Compose | One-command demo |
| Observability | structured JSON logs + job table | Enough for SIH; Prometheus later |

Contract: Python (or the Go mock) emits a **canonical quote** JSON. Go never parses HTML.

Production-at-MoSPI path (document, do not build now): airline/GDS APIs replace Playwright adapters; same quote schema. Those APIs can be called from Go directly.

---

## 12. Deployment view

```mermaid
flowchart LR
  subgraph Host["Single VM / laptop demo"]
    NG["nginx"]
    WEB["Next.js"]
    API["Go API"]
    WK["Go workers + Python adapters"]
    PG["PostgreSQL"]
    RD["Redis"]
  end
  NG --> WEB
  NG --> API
  API --> PG
  API --> RD
  WK --> PG
  WK --> RD
  WK -->|"HTTPS out"| NET["Airline / OTA / GDS"]
```

**Environments:** `local` (mock adapter + fixtures), `demo` (1 airline + 1 OTA live, rest mock), `staging` (full sample, official-looking data).

**SIH finale:** run `demo`. Live fetch on 2–3 cells; 60–90 days of fixture quotes drive the index charts.

---

## 13. Security and compliance

| Concern | Approach |
|---|---|
| No PII | Quotes are public list prices, not bookings. No names, cards, emails. |
| ToS / robots | Adapters honour rate limits, identify as research UA, backoff on 403/429. Write-up states **scraping is prototype**; production = licensed API. |
| Secrets | API keys in env, not git. |
| RBAC | Public sees aggregates only. Officers see quotes. Admin sees jobs. |
| Integrity | Raw payload hashed; index row stores `sample_version` + `compile_run_id`. |
| Retention | Raw payloads 90 days (configurable); compiled indices kept indefinitely. |

---

## 14. Non-functional requirements

| NFR | Target (pilot) |
|---|---|
| Sample size | 20 domestic + 5 international city-pairs |
| Collection frequency | Every 6 hours for official 21d/60d cells; daily for extra lead times |
| Compile | Daily by 00:30 IST; monthly lock on last calendar day |
| Latency (API) | p95 < 300 ms for index reads |
| Availability (demo) | Best-effort; failed cells retry 3× then mark missing |
| Coverage SLA | ≥ 85% of cells accepted each compile day, else quality flag on the index |
| Reproducibility | Same quotes + sample version + weights → bit-identical index |

---

## 15. Risks and mitigations

| Risk | Mitigation |
|---|---|
| OTA bot-walls / ToS | Adapter isolation; mock + GDS sandbox for demo; MoSPI API path in HLD |
| Spec drift (baggage, branded fares) | Locked sample; reject quotes that don’t match cabin/trip |
| Thin international sample | Direct routes only; DGCA quarterly international weights |
| Seasonal spikes treated as error | Event calendar (Holi, Diwali, summer) tagged, not auto-rejected |
| Judges think it is a travel app | UI labelled “Price Statistics Division”; methodology panel on every chart |

---

## 16. What is in / out of SIH scope

**Build for SIH**

- Sample manager + Go mock + 2 live-ish Python adapters
- Canonical quote schema, quality rules, carry-forward
- Jevons + Laspeyres engine
- Officer dashboard, CPI CSV, audit log
- Methodology note (1–2 pages)

**Describe only**

- Nationwide 3,000-route coverage
- Legal agreements with airlines
- Seasonal adjustment / official core inflation
- Write-back into MoSPI CAPI

---

## 17. Success criteria (jury)

1. A locked specification is visible and enforced.
2. Airline-direct and OTA quotes appear for the same cell, fee split shown.
3. National index moves for a known event (e.g. Diwali fixture).
4. Monthly series can be downloaded in a CPI-like CSV.
5. Any index point can be drilled to the quotes that produced it.
6. Team can explain Jevons vs Laspeyres and why 21 / 60 day lead times exist.
