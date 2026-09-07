#!/usr/bin/env python3
"""Collect one locked cell. Stdout is CollectResult JSON for the Go worker."""

from __future__ import annotations

import argparse
import json
import sys
from datetime import datetime
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT))

from iapi_adapters.registry import canonical_code, module_for, source_class
from iapi_adapters.schema import Cell, quote_from_offer, result_dict
from iapi_adapters.selection import select_quotes

FIXTURES = ROOT / "iapi_adapters" / "fixtures"


def load_fixture(code: str) -> dict:
    path = FIXTURES / f"{code}.json"
    if not path.exists():
        raise FileNotFoundError(f"no fixture for {code}: {path}")
    return json.loads(path.read_text())


def run(source: str, cell: Cell, departure: str, mode: str, fallback: bool) -> dict:
    code = canonical_code(source)
    cell.source_code = code
    cell.source_class = source_class(code)
    mod = module_for(code)
    warnings: list[str] = []
    http_status = 200
    err = None
    used = mode

    if mode == "live":
        from iapi_adapters.live import fetch_offers, skip_browser
        if skip_browser():
            warnings.append("LIVE_SKIPPED:LOW_MEMORY")
            if fallback:
                offers = mod.parse(load_fixture(code))
                warnings.append("FALLBACK_FIXTURE:LOW_MEMORY")
                used = "fixture"
            else:
                return result_dict(
                    quotes=[],
                    source=code,
                    mode="live",
                    http_status=None,
                    error="SOURCE_BLOCKED",
                    warnings=warnings,
                )
        else:
            try:
                dep = datetime.strptime(departure, "%Y-%m-%d")
                live = fetch_offers(code, cell, dep, timeout_s=75)
                offers = live.offers
                warnings.extend(live.warnings)
                if live.http_status:
                    http_status = live.http_status
            except Exception as e:
                raw = str(e)
                err_name = raw if raw in {"PLAYWRIGHT_MISSING", "SOURCE_BLOCKED", "NO_INVENTORY"} else "SOURCE_ERROR"
                warnings.append(err_name)
                if fallback:
                    offers = mod.parse(load_fixture(code))
                    warnings.append(f"FALLBACK_FIXTURE:{err_name}")
                    used = "fixture"
                    err = None
                else:
                    return result_dict(
                        quotes=[], source=code, mode="live", http_status=None, error=err_name, warnings=warnings
                    )
    else:
        offers = mod.parse(load_fixture(code))

    quotes = select_quotes(offers, cell)
    if used == "live":
        quotes = _ensure_live_carriers(quotes, offers, cell)
    if not quotes and err is None:
        err = "NO_INVENTORY"
        http_status = 200
    return result_dict(
        quotes=quotes,
        source=code,
        mode=used,
        http_status=http_status,
        error=err,
        warnings=warnings,
    )


def _ensure_live_carriers(quotes, offers, cell):
    """Keep 6E/AI/QP on the live DEL–BOM cell so airline sources can be filled from the same pull."""
    have = {q.airline_iata for q in quotes}
    by_al = {}
    for o in offers:
        if not o.is_direct and cell.require_direct:
            continue
        k = (o.airline_iata or "").upper()
        if k not in by_al or (o.base_fare + o.taxes + o.fuel_surcharge + o.airport_fees) < (
            by_al[k].base_fare + by_al[k].taxes + by_al[k].fuel_surcharge + by_al[k].airport_fees
        ):
            by_al[k] = o
    extra = []
    for k in ("6E", "AI", "QP"):
        if k in have or k not in by_al:
            continue
        extra.append(quote_from_offer(by_al[k]))
    return list(quotes) + extra


def main() -> int:
    p = argparse.ArgumentParser(description="IAPI source adapter — canonical quotes on stdout")
    p.add_argument("--source", required=True)
    p.add_argument("--cell", required=True, help="JSON PricingCell")
    p.add_argument("--departure", required=True, help="YYYY-MM-DD")
    p.add_argument("--mode", choices=("fixture", "live"), default="fixture")
    p.add_argument("--fallback-fixture", action="store_true")
    args = p.parse_args()
    cell = Cell.from_json(json.loads(args.cell))
    try:
        out = run(args.source, cell, args.departure, args.mode, args.fallback_fixture)
    except KeyError as e:
        json.dump(
            {"source": args.source, "mode": args.mode, "quotes": [], "http_status": None, "error": "UNKNOWN_SOURCE", "warnings": [str(e)]},
            sys.stdout,
            separators=(",", ":"),
            allow_nan=False,
        )
        sys.stdout.write("\n")
        return 1
    json.dump(out, sys.stdout, separators=(",", ":"), allow_nan=False)
    sys.stdout.write("\n")
    return 0 if not out.get("error") or out.get("quotes") else 1


if __name__ == "__main__":
    raise SystemExit(main())
