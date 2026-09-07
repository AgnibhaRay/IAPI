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


_MAX_PAYLOADS = 12
_MAX_BODY = 512 * 1024
_MAX_AIRBUS = 8 * 1024 * 1024
_MAX_PAGE_TEXT = 12_000
_KEEP_URL = (
    "airbus", "airavail", "flightlist", "flight/search", "searchresult",
    "flights", "listing", "getfares", "airsearch",
)
_BLOCK_URL = (
    "google-analytics", "googletagmanager", "doubleclick", "facebook.net",
    "moengage", "hotjar", "clarity.ms", "scorecardresearch", "trustpilot",
    "embracechat", "cdn-cgi/challenge",
)


def skip_browser() -> bool:
    """Skip Chromium only when IAPI_LIVE_BROWSER is explicitly off (Render 512MB)."""
    v = os.environ.get("IAPI_LIVE_BROWSER", "").strip().lower()
    return v in ("0", "false", "no")


def fetch_offers(code: str, cell: Cell, departure: datetime, timeout_s: float = 45) -> LiveFetch:
    try:
        from playwright.sync_api import sync_playwright
    except ImportError as e:
        raise RuntimeError("PLAYWRIGHT_MISSING") from e

    timeout_s = _timeout(timeout_s)
    warnings: list[str] = ["LIVE_PUBLIC_SEARCH"]
    payloads: list[Any] = []
    text = ""

    with sync_playwright() as p:
        browser, browser_name = _launch(p)
        warnings.append(f"BROWSER:{browser_name}")
        context = browser.new_context(
            locale="en-IN",
            timezone_id="Asia/Kolkata",
            java_script_enabled=True,
            viewport={"width": 1280, "height": 800},
            user_agent=(
                "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) "
                "AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36"
            ),
        )
        context.set_default_timeout(timeout_s * 1000)
        page = context.new_page()
        page.on("response", lambda resp: _capture_json(resp, payloads))
        try:
            page.route("**/*", _cheap_route)
            if code == "easemytrip":
                _search_easemytrip(page, cell, departure)
            else:
                page.goto(url_for(code, cell, departure), wait_until="domcontentloaded")
                _wait_results(page, timeout_s)
            try:
                text = (page.inner_text("body") or "")[:_MAX_PAGE_TEXT]
            except Exception:
                text = ""
        finally:
            try:
                context.close()
            except Exception:
                pass
            try:
                browser.close()
            except Exception:
                pass
            payloads[:] = payloads[:_MAX_PAYLOADS]

    offers = _offers_from_payloads(code, payloads)
    payloads.clear()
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
        raise RuntimeError("SOURCE_BLOCKED")
    offers = _apply_ota_fee(code, offers, warnings)
    return LiveFetch(offers=offers, warnings=warnings, http_status=200)


def _timeout(default: float) -> float:
    raw = os.environ.get("IAPI_LIVE_TIMEOUT", "").strip()
    if not raw:
        return min(default, 50)
    try:
        return max(15.0, min(float(raw), 50.0))
    except ValueError:
        return min(default, 50)


_CHROMIUM_ARGS = [
    "--no-sandbox",
    "--disable-dev-shm-usage",
    "--disable-gpu",
    "--disable-extensions",
    "--mute-audio",
    "--no-first-run",
    "--disable-background-networking",
    "--disable-sync",
    "--no-default-browser-check",
]


def _launch(p):
    prefer = os.environ.get("IAPI_BROWSER", "chromium").strip().lower()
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


def _cheap_route(route) -> None:
    try:
        url = (route.request.url or "").lower()
        if any(b in url for b in _BLOCK_URL):
            route.abort()
            return
        route.continue_()
    except Exception:
        try:
            route.continue_()
        except Exception:
            pass


def keep_payload(url: str, body: bytes) -> bool:
    """True when this XHR is a fare listing. AirAvail/AirBus_New is ~2MB."""
    if not body or body[:1] not in (b"{", b"["):
        return False
    u = (url or "").lower()
    if "farecalendar" in u or "fillcalendardata" in u:
        return False
    if any(skip in u for skip in _BLOCK_URL):
        return False
    airbus = "airbus" in u or "airavail" in u
    if len(body) > (_MAX_AIRBUS if airbus else _MAX_BODY):
        return False
    if airbus or any(k in u for k in _KEEP_URL):
        return True
    head = body[:8192]
    return b'"j"' in head and (b'"s"' in head or b"dctFltDtl" in head or b"CFee" in head)


def _capture_json(resp, payloads: list[Any]) -> None:
    url = resp.url or ""
    try:
        body = resp.body()
    except Exception:
        return
    if not keep_payload(url, body):
        return
    try:
        data = json.loads(body)
    except Exception:
        return
    if not isinstance(data, (dict, list)):
        return
    u = url.lower()
    if "airbus" in u or "airavail" in u:
        payloads.insert(0, data)
        return
    if len(payloads) >= _MAX_PAYLOADS:
        return
    payloads.append(data)


def _search_easemytrip(page, cell: Cell, departure: datetime) -> None:
    """Fill the public homepage search widget (same path a traveller uses)."""
    page.goto("https://www.easemytrip.com/", wait_until="domcontentloaded")
    page.locator("#FromSector_show").wait_for(state="visible", timeout=25000)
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
    try:
        with page.expect_response(
            lambda r: "airbus" in (r.url or "").lower() or "airavail" in (r.url or "").lower(),
            timeout=35000,
        ):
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
    except Exception:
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
    # Skip rupee chrome (gift cards, round placeholders). Live listing fares sit above this.
    fares = [n for n in amounts if 5500 <= n <= 80000]
    if not fares:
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
        if isinstance(v, (int, float)) and not isinstance(v, bool):
            return str(int(v)) if float(v).is_integer() else str(v)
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
