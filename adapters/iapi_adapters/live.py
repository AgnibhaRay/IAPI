"""Live fetch for the SIH prototype collector. Go never scrapes."""

from __future__ import annotations

import json
import os
import re
from dataclasses import dataclass, field
from datetime import datetime
from typing import Any

from iapi_adapters.money import iata, offer
from iapi_adapters.registry import source_class
from iapi_adapters.schema import Cell, Offer

SEARCH_URL = {
    "indigo": "https://www.goindigo.in/",
    "airindia": "https://www.airindia.com/",
    "akasa": "https://www.akasaair.com/",
    "easemytrip": "https://www.easemytrip.com/",
    "makemytrip": "https://www.makemytrip.com/flight/search?itinerary={o}-{d}-{date}&tripType=O&paxType=A-1_C-0_I-0&intl=false&cabinClass=E",
    "cleartrip": "https://www.cleartrip.com/flights/results?from={o}&to={d}&depart_date={date}&adults=1&class=Economy",
}

OTA_CONV = {"easemytrip": 299.0, "makemytrip": 349.0, "cleartrip": 249.0}
AIRLINE_DEFAULT = {"indigo": "6E", "airindia": "AI", "akasa": "QP"}

_RUPEE = re.compile(r"₹\s*([0-9][0-9,]*)")
_PRICE_KEYS = {
    "fare", "price", "total", "grandtotal", "amt", "amount", "fsc", "gross",
    "offerprice", "finalfare", "netfare", "tf", "grossfare", "totalfare",
    "adultfare", "publishedfare", "offeredfare", "pr", "pt",
}
_AIRLINE_KEYS = {
    "airline", "carrier", "ac", "al", "va", "airlinename", "operatingcarrier",
    "aircode", "airlinecode",
}
_FLIGHT_KEYS = {"flight", "flightnumber", "flightno", "fnm", "fn", "flno", "fl", "marketingflight"}
_STOPS_KEYS = {"stops", "stp", "stop", "connections", "st", "nstops"}


@dataclass
class LiveFetch:
    offers: list[Offer]
    warnings: list[str] = field(default_factory=list)
    http_status: int | None = 200


def url_for(code: str, cell: Cell, departure: datetime, date_fmt: str = "%d/%m/%Y") -> str:
    tmpl = SEARCH_URL[code]
    return tmpl.format(o=cell.origin, d=cell.dest, date=departure.strftime(date_fmt))


def fetch_offers(code: str, cell: Cell, departure: datetime, timeout_s: float = 45) -> LiveFetch:
    try:
        from playwright.sync_api import sync_playwright
    except ImportError as e:
        raise RuntimeError("PLAYWRIGHT_MISSING") from e

    warnings: list[str] = ["LIVE_PUBLIC_SEARCH"]
    payloads: list[Any] = []
    text = ""

    with sync_playwright() as p:
        browser, browser_name = _launch(p)
        warnings.append(f"BROWSER:{browser_name}")
        context = browser.new_context(locale="en-IN", timezone_id="Asia/Kolkata")
        page = context.new_page()
        page.set_default_timeout(timeout_s * 1000)
        page.on("response", lambda resp: _capture_json(resp, payloads))
        try:
            if code == "easemytrip":
                _search_easemytrip(page, cell, departure)
            else:
                page.goto(url_for(code, cell, departure), wait_until="domcontentloaded")
                _wait_results(page, timeout_s)
            text = page.inner_text("body")
        finally:
            browser.close()

    offers = _offers_from_payloads(code, payloads)
    if offers:
        warnings.append("LIVE_JSON")
    else:
        offers = offers_from_text(code, text)
        if offers:
            warnings.append("LIVE_UNSPLIT_TOTAL")
    if not offers:
        low = (text or "").lower()
        if "no flight" in low or "0 flights available" in low:
            raise RuntimeError("NO_INVENTORY")
        if "502" in low or "access denied" in low or "captcha" in low or "cf-challenge" in low:
            raise RuntimeError("SOURCE_BLOCKED")
        raise RuntimeError("SOURCE_BLOCKED")
    offers = _apply_ota_fee(code, offers, warnings)
    return LiveFetch(offers=offers, warnings=warnings, http_status=200)


_CHROMIUM_ARGS = [
    "--no-sandbox",
    "--disable-dev-shm-usage",
    "--disable-gpu",
    "--disable-extensions",
    "--mute-audio",
    "--no-first-run",
]


def _launch(p):
    prefer = os.environ.get("IAPI_BROWSER", "firefox").strip().lower()
    if prefer in ("chromium", "chrome"):
        # Render free is 512MB; Firefox OOMs the whole API. Stay on Chromium.
        try:
            return p.chromium.launch(headless=True, args=_CHROMIUM_ARGS), "chromium"
        except Exception:
            pass
        raise RuntimeError("SOURCE_ERROR")
    firefox_prefs = {
        "browser.cache.disk.enable": False,
        "media.autoplay.default": 5,
        "gfx.webrender.all": False,
    }
    try:
        return p.firefox.launch(headless=True, firefox_user_prefs=firefox_prefs), "firefox"
    except Exception:
        pass
    try:
        return p.chromium.launch(headless=True, args=_CHROMIUM_ARGS), "chromium"
    except Exception:
        pass
    try:
        return p.chromium.launch(channel="chrome", headless=True), "chrome"
    except Exception:
        pass
    raise RuntimeError("SOURCE_ERROR")


def _capture_json(resp, payloads: list[Any]) -> None:
    url = resp.url or ""
    if any(skip in url for skip in ("moengage", "google", "facebook", "trustpilot", "embracechat")):
        return
    try:
        body = resp.body()
    except Exception:
        return
    if not body or body[:1] not in (b"{", b"["):
        return
    try:
        data = json.loads(body)
    except Exception:
        return
    if isinstance(data, (dict, list)):
        payloads.append(data)


def _search_easemytrip(page, cell: Cell, departure: datetime) -> None:
    """Fill the public homepage search widget (same path a traveller uses)."""
    page.goto("https://www.easemytrip.com/", wait_until="domcontentloaded")
    page.wait_for_timeout(1500)
    page.locator("#FromSector_show").click()
    page.locator("#a_FromSector_show").fill(cell.origin)
    page.wait_for_timeout(400)
    page.locator("#fromautoFill").get_by_text(f"{cell.origin})").first.click()
    page.wait_for_timeout(200)
    page.locator("#a_Editbox13_show").fill(cell.dest)
    page.wait_for_timeout(500)
    page.locator("#toautoFill").get_by_text(cell.dest).first.click(force=True)
    page.wait_for_timeout(200)
    page.keyboard.press("Escape")
    date = departure.strftime("%d/%m/%Y")
    page.evaluate(
        """(d) => {
            const ov = document.getElementById('overlaybg1');
            if (ov) ov.style.display = 'none';
            const el = document.getElementById('ddate');
            if (el) el.value = d;
            if (typeof SearchFlightWithArmyTest === 'function') SearchFlightWithArmyTest();
        }""",
        date,
    )
    try:
        page.wait_for_url(re.compile(r".*(listing|FlightList).*"), timeout=25000)
    except Exception:
        pass
    try:
        page.wait_for_function(
            """() => (document.body && document.body.innerText.includes('₹')) || false""",
            timeout=25000,
        )
    except Exception:
        page.wait_for_timeout(4000)


def _wait_results(page, timeout_s: float) -> None:
    try:
        page.wait_for_function(
            """() => {
                const t = document.body ? document.body.innerText : '';
                const low = t.toLowerCase();
                return t.includes('₹') || low.includes('no flight') || t.includes('502');
            }""",
            timeout=min(int(timeout_s * 1000), 20000),
        )
    except Exception:
        page.wait_for_timeout(4000)


def _offers_from_payloads(code: str, payloads: list[Any]) -> list[Offer]:
    from iapi_adapters.registry import module_for

    out: list[Offer] = []
    mod = module_for(code)
    for data in payloads:
        if isinstance(data, dict):
            try:
                parsed = mod.parse(data)
            except Exception:
                parsed = []
            if parsed:
                out.extend(parsed)
                continue
        out.extend(offers_from_json(code, data))
    return out


def offers_from_json(code: str, data: Any) -> list[Offer]:
    found: list[Offer] = []
    _walk_json(code, data, found)
    return found


def offers_from_text(code: str, text: str) -> list[Offer]:
    amounts = [int(m.replace(",", "")) for m in _RUPEE.findall(text or "")]
    fares = [n for n in amounts if 1500 <= n <= 250000]
    if not fares:
        return []
    airline = AIRLINE_DEFAULT.get(code, "6E")
    return [
        offer(
            airline=airline,
            flight=None,
            stops=0,
            total=float(min(fares)),
            conv=0,
            brand="live-unsplit",
        )
    ]


def _apply_ota_fee(code: str, offers: list[Offer], warnings: list[str]) -> list[Offer]:
    if source_class(code) != "OTA":
        return offers
    if any(o.conv_fee > 0 for o in offers):
        warnings.append("FEE_FROM_SOURCE")
        return offers
    fee = OTA_CONV.get(code, 0.0)
    if fee <= 0:
        return offers
    for o in offers:
        if o.conv_fee <= 0:
            o.conv_fee = fee
    warnings.append("FEE_ASSUMED")
    return offers


def _walk_json(code: str, node: Any, out: list[Offer], depth: int = 0) -> None:
    if depth > 12:
        return
    if isinstance(node, list):
        for item in node[:80]:
            _walk_json(code, item, out, depth + 1)
        return
    if not isinstance(node, dict):
        return
    extracted = _offer_from_dict(code, node)
    if extracted is not None:
        out.append(extracted)
        return
    for v in node.values():
        if isinstance(v, (dict, list)):
            _walk_json(code, v, out, depth + 1)


def _offer_from_dict(code: str, d: dict[str, Any]) -> Offer | None:
    airline = _first_str(d, _AIRLINE_KEYS) or AIRLINE_DEFAULT.get(code, "")
    price = _first_number(d, _PRICE_KEYS)
    if price is None:
        nested = d.get("fare") or d.get("price") or d.get("pr")
        if isinstance(nested, dict):
            price = _first_number(nested, _PRICE_KEYS | {"base", "total", "bf"})
        elif isinstance(nested, (int, float)):
            price = float(nested)
    if price is None or not (1500 <= price <= 250000):
        return None
    code_iata = iata(airline)
    if len(code_iata) not in (2, 3):
        return None
    stops = _first_int(d, _STOPS_KEYS) or 0
    flight = _first_str(d, _FLIGHT_KEYS)
    cabin = str(d.get("cabin") or "ECONOMY")
    brand = _first_str(d, {"brand", "farebrand", "farefamily", "fb", "rbd"})
    student = bool(d.get("student") or d.get("defence") or d.get("concession"))
    return offer(
        airline=code_iata,
        flight=flight,
        stops=int(stops),
        cabin=cabin,
        total=float(price),
        conv=float(d.get("convenienceFee") or d.get("conv_fee") or d.get("convFee") or 0),
        brand=brand or "live",
        student=student,
        promo=bool(d.get("promo")),
    )


def _first_str(d: dict[str, Any], keys: set[str]) -> str | None:
    lower = {k.lower(): v for k, v in d.items()}
    for k in keys:
        v = lower.get(k)
        if isinstance(v, str) and v.strip():
            return v.strip()
    return None


def _first_number(d: dict[str, Any], keys: set[str]) -> float | None:
    lower = {k.lower(): v for k, v in d.items()}
    for k in keys:
        v = lower.get(k)
        if isinstance(v, bool):
            continue
        if isinstance(v, (int, float)) and v > 0:
            return float(v)
        if isinstance(v, str):
            s = v.replace(",", "").replace("₹", "").strip()
            try:
                n = float(s)
            except ValueError:
                continue
            if n > 0:
                return n
    return None


def _first_int(d: dict[str, Any], keys: set[str]) -> int | None:
    n = _first_number(d, keys)
    if n is None:
        return None
    return int(n)
