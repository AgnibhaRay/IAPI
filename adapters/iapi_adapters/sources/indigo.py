from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    out: list[Offer] = []
    for f in payload.get("flights") or []:
        fare = f.get("fare") or {}
        out.append(
            offer(
                airline=f.get("airline") or "6E",
                flight=f.get("flightNumber") or f.get("flight_key"),
                stops=int(f.get("stops") or 0),
                cabin=f.get("cabin") or "ECONOMY",
                base=fare.get("base"),
                taxes=float(fare.get("taxes") or 0),
                fuel=float(fare.get("fuel") or 0),
                airport=float(fare.get("airport") or 0),
                conv=0,
                brand=fare.get("brand") or f.get("fareBrand"),
                promo=bool(f.get("promo")),
                student=bool(f.get("concession")),
                refundable=f.get("refundable"),
            )
        )
    return out
