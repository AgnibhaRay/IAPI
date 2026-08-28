from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    airbus = parse_airbus(payload)
    if airbus:
        return airbus
    rows = (
        payload.get("results")
        or payload.get("flights")
        or payload.get("lst")
        or payload.get("J")
        or payload.get("ALst")
        or payload.get("flt")
        or []
    )
    out: list[Offer] = []
    for r in rows:
        if not isinstance(r, dict):
            continue
        fare = r.get("fare") if isinstance(r.get("fare"), dict) else r
        base = fare.get("base") if isinstance(fare, dict) else r.get("base")
        total = None
        if base is None:
            total = r.get("total") or r.get("Fsc") or r.get("fsc") or r.get("TF")
        try:
            out.append(
                offer(
                    airline=r.get("airline") or r.get("carrier") or r.get("AC") or r.get("ac"),
                    flight=r.get("flight") or r.get("flightNumber") or r.get("FNM") or r.get("fnm"),
                    stops=int(r.get("stops") or r.get("Stp") or r.get("stp") or 0),
                    cabin=r.get("cabin") or "ECONOMY",
                    base=base,
                    taxes=float((fare.get("taxes") if isinstance(fare, dict) else None) or r.get("taxes") or 0),
                    fuel=float((fare.get("fuel") if isinstance(fare, dict) else None) or r.get("fuel") or 0),
                    airport=float((fare.get("airport") if isinstance(fare, dict) else None) or r.get("airport") or 0),
                    conv=float(r.get("convenienceFee") or r.get("conv_fee") or 0),
                    total=total,
                    brand=r.get("fareBrand") or r.get("brand"),
                    promo=bool(r.get("promo")),
                    student=bool(r.get("student") or r.get("defence")),
                )
            )
        except (TypeError, ValueError):
            continue
    return out


def parse_airbus(payload: dict[str, Any]) -> list[Offer]:
    """EaseMyTrip AirAvail listing JSON (j[].s[] + dctFltDtl)."""
    blocks = payload.get("j")
    details = payload.get("dctFltDtl") or {}
    if not isinstance(blocks, list):
        return []
    conv = float(payload.get("CFee") or 0)
    out: list[Offer] = []
    for block in blocks:
        if not isinstance(block, dict):
            continue
        for row in block.get("s") or []:
            if not isinstance(row, dict):
                continue
            tf = row.get("TF") or row.get("TotalFare") or row.get("PT")
            if not tf:
                continue
            airline, flight, stops = _row_identity(row, details)
            if not airline:
                continue
            try:
                o = offer(
                    airline=airline,
                    flight=flight,
                    stops=stops,
                    total=float(tf),
                    conv=0,
                    brand="live",
                    refundable=row.get("RF") if isinstance(row.get("RF"), bool) else None,
                )
            except (TypeError, ValueError):
                continue
            if conv:
                o.conv_fee = conv
            out.append(o)
    return out


def _row_identity(row: dict[str, Any], details: dict[str, Any]) -> tuple[str, str | None, int]:
    brands = row.get("b") or []
    brand = brands[0] if brands and isinstance(brands[0], dict) else {}
    fl = brand.get("FL") or []
    det: dict[str, Any] = {}
    if fl:
        key = str(fl[0])
        maybe = details.get(key) or details.get(fl[0])
        if isinstance(maybe, dict):
            det = maybe
    airline = str(det.get("AC") or row.get("AC") or "")
    fn = str(det.get("FN") or row.get("FN") or "").strip()
    flight = f"{airline}{fn}".replace(" ", "") if airline or fn else None
    stops_raw = brand.get("stp") if brand.get("stp") is not None else det.get("STP")
    try:
        stops = int(stops_raw or 0)
    except (TypeError, ValueError):
        stops = 0
    return airline, flight, stops
