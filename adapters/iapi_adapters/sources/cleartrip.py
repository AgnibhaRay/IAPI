from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    out: list[Offer] = []
    for r in payload.get("list") or payload.get("results") or payload.get("flights") or []:
        fare = r.get("pr") or r.get("fare") or r
        base = taxes = fuel = airport = conv = None
        total = None
        if isinstance(fare, dict):
            base = fare.get("base")
            taxes = float(fare.get("taxes") or 0)
            fuel = float(fare.get("fuel") or 0)
            airport = float(fare.get("airport") or 0)
            conv = float(fare.get("convenienceFee") or r.get("convenienceFee") or 0)
            if base is None:
                total = fare.get("total")
        elif isinstance(fare, (int, float)):
            total = float(fare)
            taxes = fuel = airport = 0
            conv = float(r.get("convenienceFee") or 0)
        else:
            continue
        out.append(
            offer(
                airline=r.get("al") or r.get("airline"),
                flight=r.get("fl") or r.get("flight"),
                stops=int(r.get("st") or r.get("stops") or 0),
                cabin=r.get("cabin") or "ECONOMY",
                base=base,
                taxes=float(taxes or 0),
                fuel=float(fuel or 0),
                airport=float(airport or 0),
                conv=float(conv or 0),
                total=total,
                brand=r.get("fb") or r.get("brand"),
                promo=bool(r.get("promo")),
            )
        )
    return out
