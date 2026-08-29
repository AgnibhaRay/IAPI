from __future__ import annotations

from iapi_adapters.schema import Offer

IATA = {
    "indigo": "6E",
    "6e": "6E",
    "air india": "AI",
    "airindia": "AI",
    "ai": "AI",
    "akasa": "QP",
    "akasa air": "QP",
    "qp": "QP",
    "spicejet": "SG",
    "vistara": "UK",
}


def iata(raw: str | None) -> str:
    if not raw:
        return ""
    s = str(raw).strip()
    if len(s) in (2, 3) and s.isalpha():
        return s.upper()
    return IATA.get(s.lower(), s[:3].upper())


def _flight_key(flight: object) -> str | None:
    if flight is None:
        return None
    s = str(flight).strip()
    if not s or s.lower() in {"none", "null"}:
        return None
    return s


def split_all_in(total: float, conv_fee: float = 0.0) -> dict[str, float]:
    """When a vendor only publishes one all-in number, allocate CPI vs fee."""
    cpi = round(max(total - conv_fee, 0) + 1e-9, 2)
    taxes = round(cpi * 0.12, 2)
    fuel = round(cpi * 0.05, 2)
    airport = 120.0 if cpi > 200 else 0.0
    base = round(cpi - taxes - fuel - airport, 2)
    if base < 1:
        base, taxes, fuel, airport = cpi, 0.0, 0.0, 0.0
    return {
        "base_fare": base,
        "taxes": taxes,
        "fuel_surcharge": fuel,
        "airport_fees": airport,
        "conv_fee": round(conv_fee, 2),
    }


def offer(
    *,
    airline: str,
    flight: str | None,
    stops: int,
    cabin: str = "ECONOMY",
    base: float | None = None,
    taxes: float = 0,
    fuel: float = 0,
    airport: float = 0,
    conv: float = 0,
    total: float | None = None,
    brand: str | None = None,
    promo: bool = False,
    student: bool = False,
    refundable: bool | None = None,
) -> Offer:
    if base is None:
        if total is None:
            raise ValueError("need base or total")
        parts = split_all_in(total, conv)
        base = parts["base_fare"]
        taxes = parts["taxes"]
        fuel = parts["fuel_surcharge"]
        airport = parts["airport_fees"]
        conv = parts["conv_fee"]
    return Offer(
        airline_iata=iata(airline),
        flight_key=_flight_key(flight),
        is_direct=int(stops or 0) == 0,
        cabin=(cabin or "ECONOMY").upper(),
        base_fare=float(base),
        taxes=float(taxes),
        fuel_surcharge=float(fuel),
        airport_fees=float(airport),
        conv_fee=float(conv),
        fare_brand=brand,
        refundable=refundable,
        promo=promo,
        student_or_defence=student,
    )
