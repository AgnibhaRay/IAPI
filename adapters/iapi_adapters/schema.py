"""Canonical quote contract. Go never parses HTML — only this JSON."""

from __future__ import annotations

from dataclasses import dataclass, field
from typing import Any


@dataclass
class Cell:
    origin: str
    dest: str
    cabin: str = "ECONOMY"
    trip_type: str = "ONE_WAY"
    require_direct: bool = False
    source_code: str = ""
    source_class: str = "AIRLINE_DIRECT"
    lead_days: int = 21
    dow: int = 1

    @classmethod
    def from_json(cls, d: dict[str, Any]) -> Cell:
        return cls(
            origin=str(d["origin"]).upper(),
            dest=str(d["dest"]).upper(),
            cabin=str(d.get("cabin") or "ECONOMY").upper(),
            trip_type=str(d.get("trip_type") or "ONE_WAY").upper(),
            require_direct=bool(d.get("require_direct")),
            source_code=str(d.get("source_code") or ""),
            source_class=str(d.get("source_class") or "AIRLINE_DIRECT"),
            lead_days=int(d.get("lead_days") or 21),
            dow=int(d.get("dow") or 1),
        )


@dataclass
class Offer:
    """Vendor-neutral fare before CPI identity is applied."""

    airline_iata: str
    flight_key: str | None
    is_direct: bool
    cabin: str
    base_fare: float
    taxes: float
    fuel_surcharge: float
    airport_fees: float
    conv_fee: float
    fare_brand: str | None = None
    refundable: bool | None = None
    promo: bool = False
    student_or_defence: bool = False
    currency: str = "INR"


@dataclass
class CanonicalQuote:
    airline_iata: str
    flight_key: str | None
    is_direct: bool
    currency: str
    base_fare: float
    taxes: float
    fuel_surcharge: float
    airport_fees: float
    conv_fee: float
    all_in_cpi: float
    all_in_consumer: float
    fare_brand: str | None
    refundable: bool | None
    warnings: list[str] = field(default_factory=list)

    def to_dict(self) -> dict[str, Any]:
        fk = self.flight_key
        if fk is not None:
            fk = str(fk).strip() or None
        return {
            "airline_iata": str(self.airline_iata or "").upper(),
            "flight_key": fk,
            "is_direct": bool(self.is_direct),
            "currency": self.currency or "INR",
            "base_fare": _num(self.base_fare),
            "taxes": _num(self.taxes),
            "fuel_surcharge": _num(self.fuel_surcharge),
            "airport_fees": _num(self.airport_fees),
            "conv_fee": _num(self.conv_fee),
            "all_in_cpi": _num(self.all_in_cpi),
            "all_in_consumer": _num(self.all_in_consumer),
            "fare_brand": self.fare_brand if self.fare_brand is None else str(self.fare_brand),
            "refundable": self.refundable if isinstance(self.refundable, bool) else None,
            "warnings": list(self.warnings or []),
        }


def _num(x: Any) -> float:
    try:
        n = float(x)
    except (TypeError, ValueError):
        return 0.0
    if n != n or n in (float("inf"), float("-inf")):  # NaN or Inf
        return 0.0
    return round2(n)


def round2(x: float) -> float:
    return round(x + 1e-9, 2)


def quote_from_offer(o: Offer, warnings: list[str] | None = None) -> CanonicalQuote:
    cpi = round2(o.base_fare + o.taxes + o.fuel_surcharge + o.airport_fees)
    fee = round2(o.conv_fee)
    return CanonicalQuote(
        airline_iata=o.airline_iata.upper(),
        flight_key=o.flight_key,
        is_direct=o.is_direct,
        currency=o.currency or "INR",
        base_fare=round2(o.base_fare),
        taxes=round2(o.taxes),
        fuel_surcharge=round2(o.fuel_surcharge),
        airport_fees=round2(o.airport_fees),
        conv_fee=fee,
        all_in_cpi=cpi,
        all_in_consumer=round2(cpi + fee),
        fare_brand=o.fare_brand,
        refundable=o.refundable,
        warnings=list(warnings or []),
    )


def result_dict(
    *,
    quotes: list[CanonicalQuote],
    source: str,
    mode: str,
    http_status: int | None = 200,
    error: str | None = None,
    warnings: list[str] | None = None,
) -> dict[str, Any]:
    return {
        "source": source,
        "mode": mode,
        "quotes": [q.to_dict() for q in quotes],
        "http_status": http_status,
        "error": error,
        "warnings": warnings or [],
    }
