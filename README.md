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
| [docs/SIH26056_Presenter_Brief.pdf](docs/SIH26056_Presenter_Brief.pdf) | Speaking notes for the idea PPT (shareable) |
| [docs/SIH26056_Designer_Brief.md](docs/SIH26056_Designer_Brief.md) | Copy for the official 6-slide SIH idea PPT |
| [docs/SIH2026-IDEA-Presentation-Format.pdf](docs/SIH2026-IDEA-Presentation-Format.pdf) | Official SIH idea-presentation template |

Regenerate the team-plan PDF:

```bash
python3 scripts/generate_team_plan_pdf.py
```

## Run v1 locally

With Neon (`.env` with `DATABASE_URL`):

```bash
go test ./...
go run ./cmd/worker all --reset   # migrate + mock quotes + compile
go run ./cmd/api                  # http://127.0.0.1:8088
cd web && npm run dev -- -p 3000 # dashboard http://127.0.0.1:3000
```

Or Compose Postgres on **5434** (`docker compose up -d`) if you are not using Neon.

The dashboard proxies `/backend/*` to the Go API (`IAPI_API_ORIGIN`, default `http://127.0.0.1:8088`).

## Deploy (Vercel + Render + Neon)

1. **Neon** — create a project, copy the connection URI into `.env` as `DATABASE_URL` (gitignored). Seed once: `go run ./cmd/worker all --reset`.
2. **Render** — New Web Service from this repo, Docker runtime (`Dockerfile`). Health check `/v1/health`. Set `DATABASE_URL` to the same Neon URI. The process listens on Render’s `PORT`.
3. **Vercel** — import the repo, **Root Directory** `web`. Set `IAPI_API_ORIGIN` to the Render URL (no trailing slash), e.g. `https://iapi-api.onrender.com`. Redeploy after that env is set so the `/backend` rewrite is baked in.

Free Render and Neon both sleep when idle; open the site a minute before a demo.

Do not commit `.env`. Rotate the Neon password if it was pasted into chat or a ticket.

Useful API checks:

- `GET /v1/health`
- `GET /v1/methodology`
- `GET /v1/indices?code=AAPI-D&frequency=DAILY&from=2026-11-05&to=2026-11-12`
- `GET /v1/indices?code=AAPI-M&frequency=MONTHLY&from=2026-06-01&to=2026-11-01`
- `GET /v1/exports/cpi-airfare.csv?month=2026-11`

v1 uses a **Go mock fixture** (June–November 2026, Diwali spike in early November). Live Python adapters and officer login are not wired yet.

## Status

v1: schema, mock seed, index engine, HTTP API, Next.js dashboard. Not yet: officer REVIEW workflow, live scrapers, JWT.

## Licence / use

Internal SIH team materials. Not an official MoSPI product.
