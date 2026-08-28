# IAPI

**India Airfare Price Index** — SIH 2026 problem statement **SIH26056** (MoSPI).

A CPI-grade index of airline-direct and OTA fares for India. It automates the airfare item already in CPI 2024 so MoSPI can augment official inflation measurement. This is a **price index**, not a flight-booking product.

Official cells follow CPI 2024: **21-day** domestic and **60-day** international booking windows, DGCA-weighted routes, Jevons elementary indices and a Laspeyres national aggregate.

## Tech stack

Go owns the backend. Python is only for live source adapters. The index engine never talks to a website.

| Layer | Choice |
|---|---|
| API, jobs, index engine | **Go** (`net/http` or chi, pgx, asynq or Redis workers) |
| Source adapters | **Python 3.12** + Playwright / httpx (airline, OTA); mock adapter can live in Go |
| Database | PostgreSQL 16 |
| Queue / locks | Redis |
| Dashboard | Next.js (React) |
| Packaging | Docker Compose |

## Documents

| File | What it is |
|---|---|
| [docs/HLD.md](docs/HLD.md) | High-level design |
| [docs/LLD.md](docs/LLD.md) | Low-level design (schema, jobs, APIs) |
| [docs/SIH26056_IAPI_Team_Plan.pdf](docs/SIH26056_IAPI_Team_Plan.pdf) | Team plan (shareable) |
| [docs/SIH26056_Designer_Brief.md](docs/SIH26056_Designer_Brief.md) | Copy for the official 6-slide SIH idea PPT |
| [docs/SIH2026-IDEA-Presentation-Format.pdf](docs/SIH2026-IDEA-Presentation-Format.pdf) | Official SIH idea-presentation template |

Regenerate the team-plan PDF:

```bash
python3 scripts/generate_team_plan_pdf.py
```

## Status

Design and idea-round materials. Implementation (schema, mock collectors, index engine, dashboard) is next.

## Licence / use

Internal SIH team materials. Not an official MoSPI product.
