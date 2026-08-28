from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    out: list[Offer] = []
    for f in payload.get("trips") or payload.get("flights") or []:
        fare = f.get("fare") or {}
        out.append(
            offer(
                airline=f.get("airline") or "QP",
                flight=f.get("flightNumber"),
                stops=int(f.get("stops") or 0),
                cabin=f.get("cabin") or "ECONOMY",
                base=fare.get("base"),
                taxes=float(fare.get("taxes") or 0),
                fuel=float(fare.get("fuel") or 0),
                airport=float(fare.get("airport") or 0),
                conv=0,
                brand=fare.get("brand") or "Saver",
                promo=bool(f.get("promo")),
            )
        )
    return out
