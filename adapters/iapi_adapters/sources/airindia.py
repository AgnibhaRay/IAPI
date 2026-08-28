from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    out: list[Offer] = []
    for f in payload.get("itineraries") or payload.get("flights") or []:
        fare = f.get("price") or f.get("fare") or {}
        out.append(
            offer(
                airline=f.get("carrier") or f.get("airline") or "AI",
                flight=f.get("flightNumber") or f.get("marketingFlight"),
                stops=int(f.get("stops") or f.get("connections") or 0),
                cabin=f.get("cabin") or "ECONOMY",
                base=fare.get("base") or fare.get("baseFare"),
                taxes=float(fare.get("taxes") or fare.get("surcharges") or 0),
                fuel=float(fare.get("yq") or fare.get("fuel") or 0),
                airport=float(fare.get("airport") or 0),
                conv=0,
                brand=fare.get("brand") or f.get("rbd"),
                promo=bool(f.get("promo")),
                refundable=f.get("refundable"),
            )
        )
    return out
