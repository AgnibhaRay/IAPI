# Source adapters

Python owns HTML and vendor JSON. Go never parses a page — it execs this CLI and reads stdout.

```bash
python3 adapters/collect.py \
  --source indigo \
  --cell '{"origin":"DEL","dest":"BOM","cabin":"ECONOMY","trip_type":"ONE_WAY","require_direct":true}' \
  --departure 2026-11-24 \
  --mode fixture
```

`--source` is one of: `indigo`, `airindia`, `akasa`, `easemytrip`, `makemytrip`, `cleartrip` (aliases: `6e`, `ai`, `qp`, `emt`, `mmt`, `ct`).

`--mode fixture` (default) parses a golden payload under `iapi_adapters/fixtures/`. That path has no extra dependencies.

`--mode live` fills EaseMyTrip’s public search (Firefox) and maps the listing JSON to canonical quotes. Other sources still use a best-effort public URL. On block: `SOURCE_ERROR` / `SOURCE_BLOCKED`. `--fallback-fixture` keeps the demo cell green. Live is not on `worker all`.

Same JSON from Go:

```bash
go run ./cmd/worker collect --source mmt --cell '{"origin":"DEL","dest":"BOM"}' --departure 2026-11-24 --mode fixture
```

Selection (LLD §4): economy, drop student/defence/promo, drop connecting if `require_direct`, airline = cheapest CPI fare, OTA = cheapest fare per airline then top 3. CPI price is base+taxes+fuel+airport; OTA convenience fee is stored separately.
