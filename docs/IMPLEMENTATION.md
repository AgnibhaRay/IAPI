# IAPI implementation

**System:** India Airfare Price Index (SIH26056, MoSPI)  
**Repo:** [AgnibhaRay/IAPI](https://github.com/AgnibhaRay/IAPI)  
**This note:** what is built as of 30 August 2026, including the mentor `plan.md` items.

IAPI is an official-statistics prototype, not a booking product. Locked methodology: 21-day domestic / 60-day international leads, DGCA weights, Jevons then Laspeyres, CPI price = base + taxes + fuel + airport, **OTA convenience fee excluded**. Go compiles the index. Python only collects. **The index engine never parses HTML.**

---

## 1. What `plan.md` asked for

Mentor review ahead of the 20 September idea-round. Five items were in scope; three “later” items were named only.

| # | Priority | Item | Status |
|---|---|---|---|
| 1 | Critical | Team Plan §9 stack = Go API + Python adapters (not FastAPI/Redis/Celery) | Done |
| 2 | Critical | Write `audit_log` on quote status change and compile finish | Done |
| 3 | Important | `POST /v1/quotes/{id}/review`, `POST /v1/admin/compile`, dashboard accept/reject | Done |
| 4 | Important | Shared officer API key on write/officer routes | Done |
| 5 | Important | CI: `go test ./...` and Python unittests on push | Done |

---

## 2. Plan item 1 — stack documentation

The shareable Team Plan (`docs/SIH26056_IAPI_Team_Plan.pdf`, generated from `scripts/generate_team_plan_pdf.py`) §9 table now matches the repo and PPT:

- API, jobs, index engine → Go (`net/http`, pgx, goose)
- Collectors → Python 3.12 + Playwright, adapters only
- Queue / cron → Go worker; Redis optional
- Auth (v1) → shared officer key; JWT deferred

Two leftover “Redis required” lines in the same PDF (deployment sentence, week-one Backend A task) were aligned. `README.md` tech-stack table matches.

Regenerate: `python3 scripts/generate_team_plan_pdf.py`

---

## 3. Plan item 2 — `audit_log`

Schema already had `audit_log` (`migrations/00001_init.sql`). Inserts now happen in the same transaction as the state change.

| Event | Action | Writer |
|---|---|---|
| Officer accept/reject | `QUOTE_STATUS` on `quotes` | `store.ReviewQuote` |
| Single compile (worker or officer) | `COMPILE_FINISHED` on `compile_runs` | `store.SaveCompileTx` |
| History batch compile (`worker all`) | `COMPILE_FINISHED` with `{batch: true, n_runs}` | `store.FlushCompileBatch` |

Helpers live in `internal/store/audit.go`. Payload is JSON (`from`/`to`/`reason` for reviews; frequency/period/notes for compiles).

---

## 4. Plan items 3–4 — officer write path

### API

| Method | Path | What it does |
|---|---|---|
| `POST` | `/v1/quotes/{id}/review` | Body `{ "decision": "ACCEPT"\|"REJECT", "reason"\|"note": "..." }`. Updates `quotes.status`, `reviewed_by`, `reviewed_at`, `reject_reason`. Audits. Does **not** auto-recompile. |
| `POST` | `/v1/admin/compile` | Query or JSON `date` (default today IST). Loads ACCEPTED quotes, runs Jevons + Laspeyres, writes one compile run + lineage. |
| `GET`/`POST` | `/v1/collect/live` | Existing live/fixture collector. Now officer-gated. |

Public reads (`/v1/health`, `/v1/indices`, `/v1/quotes`, CSV export) stay open.

### Officer key

Env: `IAPI_OFFICER_KEY`.

- **Unset** (local, CI): write routes stay open so existing collect tests keep working.
- **Set**: require `X-Officer-Key` or `Authorization: Bearer <key>` (constant-time compare). `401 UNAUTHORIZED` otherwise.
- CORS allows `X-Officer-Key` and `X-Officer-Actor`. Optional actor header defaults to `officer`.

Dashboard: `web/next.config.ts` copies `IAPI_OFFICER_KEY` (or `NEXT_PUBLIC_OFFICER_KEY`) into `NEXT_PUBLIC_OFFICER_KEY`. The Quotes page and Live collect send the header. Set the **same** value on Render and Vercel for a locked demo; leave it unset for an open local demo.

JWT roles (`public` / `officer` / `admin`) are **not** built. That is the deferred post-submission item from the plan.

### Dashboard

`/quotes` is the officer REVIEW screen:

- Filter origin / dest / date / status (including ALL)
- **Accept** / **Reject** on each row (reject prompts for a reason)
- **Recompile this date** calls `POST /v1/admin/compile`

Seeded fixture quotes are all `ACCEPTED`. The REVIEW filter is empty until an officer rejects one (or a future collector flags a cell). Compile still uses ACCEPTED only.

---

## 5. Plan item 5 — CI

`.github/workflows/test.yml` runs on every push and pull request:

1. `go test ./...` with Go from `go.mod` (1.26.2)
2. `python3 -m unittest discover -s adapters/tests -t adapters` on Python 3.12

`.github/workflows/keepalive.yml` is unchanged (Render/Neon free-tier ping).

---

## 6. Already shipped (not in `plan.md`, still part of the build)

These were in place before this pass. The plan marked the engine, schema, adapter boundary, and sample YAML as “confirmed working.”

**Index engine** (`internal/index/engine.go`): Jevons elementary → Laspeyres national aggregate, DGCA weights, 7-day carry-forward, 85% coverage flag. Unit-tested.

**Compiled series:** Go fixture seed, June–November 2026, Diwali spike in early November. `worker all` stays on fixtures. Live collect is **not** on the compile path.

**Python adapters** (`adapters/`): six sources (IndiGo, Air India, Akasa, EaseMyTrip, MakeMyTrip, Cleartrip). `--mode fixture|live`, `--fallback-fixture`. Go `internal/adapter` execs `collect.py` and decodes `CanonicalQuote` JSON only.

**Live collect:** `GET|POST /v1/collect/live`. Default cell DEL–BOM economy one-way, `require_direct`, 21-day Tuesday. EaseMyTrip is the live prototype (public widget). `IAPI_LIVE_ASYNC=1` returns `202` + poll. On Render free tier (512 MB), `IAPI_LIVE_BROWSER=0` skips Firefox and returns the golden fixture with `LIVE_SKIPPED:LOW_MEMORY` so Chromium cannot OOM the API.

**Dashboard:** Next.js on Vercel (`web/`), rewrite `/backend` → `IAPI_API_ORIGIN`. Live tab at `/live`. Index / compare / routes / spread / sample screens read the compiled fixture series.

**Deploy:** API `https://iapi-api.onrender.com` (Docker, Neon). Dashboard `https://iapi-rho.vercel.app`. Render auto-deploy webhook is unreliable; use `render deploys create` when shipping the API.

---

## 7. Later — named, not built

From `plan.md`:

- Production collection should move from scraping to **licensed airline/GDS APIs**. Architecture already assumes adapters; Playwright is one adapter.
- Sample is **8 domestic + 5 international** routes vs a ~20-route target. Call this “next,” not a silent gap.
- Render + Neon free tier **sleep when idle**. Fine for the idea-round demo; paid tier is a budget item for real 6-hourly collection.

Also still deferred from the LLD: JWT login, `/v1/me`, `/v1/admin/runs`, enqueue-one-cell collect, Redis/asynq job queue.

---

## 8. How to exercise the new officer path locally

```bash
# tests
go test ./...
python3 -m unittest discover -s adapters/tests -t adapters

# API (officer key optional)
go run ./cmd/api

# dashboard
cd web && npm run dev -- -p 3000
```

Without a key:

```bash
curl -sS -X POST http://127.0.0.1:8088/v1/quotes/$QUOTE_ID/review \
  -H 'Content-Type: application/json' \
  -d '{"decision":"REJECT","reason":"demo"}'

curl -sS -X POST http://127.0.0.1:8088/v1/admin/compile \
  -H 'Content-Type: application/json' \
  -d '{"date":"2026-11-08"}'
```

With a key, add `-H "X-Officer-Key: $IAPI_OFFICER_KEY"`. Then open `/quotes`, reject one fare, recompile that date, and confirm `/` still charts (compile uses ACCEPTED only).

Do not reseed Neon unless you intend to rewrite the demo history.

---

## 9. Files this plan pass added or changed

| Area | Files |
|---|---|
| Audit + review + recompile | `internal/store/audit.go`, `internal/store/review.go`, `internal/store/query.go` |
| API + auth | `cmd/api/main.go`, `cmd/api/officer.go`, `cmd/api/officer_test.go` |
| Dashboard | `web/src/app/quotes/page.tsx`, `web/src/lib/api.ts`, `web/next.config.ts` |
| CI | `.github/workflows/test.yml` |
| Docs | `scripts/generate_team_plan_pdf.py`, `docs/SIH26056_IAPI_Team_Plan.pdf`, `docs/LLD.md` §9.1, `README.md`, `.env.example`, this file |
