"""Locked selection rules from LLD §4 — run after parse, before JSON out."""

from __future__ import annotations

from iapi_adapters.schema import CanonicalQuote, Cell, Offer, quote_from_offer

PROMO_BRANDS = ("student", "defence", "defense", "armed forces", "corporate", "armedforces")


def _keep(o: Offer, cell: Cell) -> bool:
    if o.currency and o.currency != "INR":
        return False
    if cell.cabin and o.cabin.upper() != cell.cabin.upper():
        return False
    if cell.require_direct and not o.is_direct:
        return False
    if o.promo or o.student_or_defence:
        return False
    brand = (o.fare_brand or "").lower()
    if any(p in brand for p in PROMO_BRANDS):
        return False
    if o.base_fare + o.taxes + o.fuel_surcharge + o.airport_fees <= 0:
        return False
    return True


def select_quotes(offers: list[Offer], cell: Cell) -> list[CanonicalQuote]:
    kept = [o for o in offers if _keep(o, cell)]
    if not kept:
        return []
    airline = cell.source_class == "AIRLINE_DIRECT" or cell.source_class == ""

    def cpi(o: Offer) -> float:
        return o.base_fare + o.taxes + o.fuel_surcharge + o.airport_fees

    if airline:
        best = min(kept, key=cpi)
        return [quote_from_offer(best)]

    by_al: dict[str, Offer] = {}
    for o in kept:
        k = o.airline_iata.upper()
        if k not in by_al or cpi(o) < cpi(by_al[k]):
            by_al[k] = o
    ranked = sorted(by_al.values(), key=cpi)[:3]
    return [quote_from_offer(o) for o in ranked]
