from iapi_adapters.sources import airindia, akasa, cleartrip, easemytrip, indigo, makemytrip

SOURCES = {
    "indigo": indigo,
    "6e": indigo,
    "airindia": airindia,
    "air_india": airindia,
    "ai": airindia,
    "akasa": akasa,
    "qp": akasa,
    "easemytrip": easemytrip,
    "emt": easemytrip,
    "makemytrip": makemytrip,
    "mmt": makemytrip,
    "cleartrip": cleartrip,
    "ct": cleartrip,
}

AIRLINE = {"indigo", "airindia", "akasa", "6e", "ai", "qp", "air_india"}
OTA = {"easemytrip", "emt", "makemytrip", "mmt", "cleartrip", "ct"}


def canonical_code(name: str) -> str:
    n = name.lower().strip()
    if n in ("6e", "indigo"):
        return "indigo"
    if n in ("ai", "airindia", "air_india"):
        return "airindia"
    if n in ("qp", "akasa"):
        return "akasa"
    if n in ("emt", "easemytrip"):
        return "easemytrip"
    if n in ("mmt", "makemytrip"):
        return "makemytrip"
    if n in ("ct", "cleartrip"):
        return "cleartrip"
    return n


def source_class(code: str) -> str:
    c = canonical_code(code)
    if c in {"indigo", "airindia", "akasa"}:
        return "AIRLINE_DIRECT"
    return "OTA"


def module_for(name: str):
    key = name.lower().strip()
    if key not in SOURCES:
        raise KeyError(f"unknown source {name!r}; known: indigo, airindia, akasa, easemytrip, makemytrip, cleartrip")
    return SOURCES[key]
