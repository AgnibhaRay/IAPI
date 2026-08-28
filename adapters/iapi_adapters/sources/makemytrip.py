from __future__ import annotations

from typing import Any

from iapi_adapters.money import offer
from iapi_adapters.schema import Offer


def parse(payload: dict[str, Any]) -> list[Offer]:
    out: list[Offer] = []
    for r in payload.get("sft") or payload.get("results") or payload.get("flights") or []:
        fare = r.get("fare") or r
        out.append(
            offer(
                airline=r.get("airline") or r.get("al") or fare.get("airline"),
                flight=r.get("flightNo") or r.get("flight") or r.get("fn"),
                stops=int(r.get("stops") or r.get("stp") or 0),
                cabin=r.get("cabin") or "ECONOMY",
                base=fare.get("base") or fare.get("bf"),
                taxes=float(fare.get("taxes") or fare.get("tax") or 0),
                fuel=float(fare.get("fuel") or fare.get("yq") or 0),
                airport=float(fare.get("airport") or fare.get("udf") or 0),
                conv=float(fare.get("convenienceFee") or fare.get("convFee") or r.get("convenienceFee") or 0),
                total=fare.get("total") if fare.get("base") is None and fare.get("bf") is None else None,
                brand=r.get("fareFamily") or fare.get("brand"),
                promo=bool(r.get("promo")),
            )
        )
    return out
