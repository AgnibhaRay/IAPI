import json
import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT))

from iapi_adapters.registry import module_for, source_class
from iapi_adapters.schema import Cell
from iapi_adapters.selection import select_quotes


def fixture(code: str) -> dict:
    return json.loads((ROOT / "iapi_adapters" / "fixtures" / f"{code}.json").read_text())


CELL = Cell(origin="DEL", dest="BOM", cabin="ECONOMY", source_class="AIRLINE_DIRECT")


class ParseTests(unittest.TestCase):
    def test_indigo_require_direct_skips_connecting(self):
        cell = Cell(origin="DEL", dest="BOM", cabin="ECONOMY", source_class="AIRLINE_DIRECT", require_direct=True)
        q = select_quotes(module_for("indigo").parse(fixture("indigo")), cell)
        self.assertEqual(len(q), 1)
        self.assertEqual(q[0].flight_key, "6E-201")
        self.assertTrue(q[0].is_direct)

    def test_indigo_cheapest_economy(self):
        CELL.source_class = "AIRLINE_DIRECT"
        q = select_quotes(module_for("indigo").parse(fixture("indigo")), CELL)
        self.assertEqual(len(q), 1)
        self.assertEqual(q[0].airline_iata, "6E")
        self.assertEqual(q[0].conv_fee, 0)
        self.assertAlmostEqual(q[0].all_in_cpi, q[0].base_fare + q[0].taxes + q[0].fuel_surcharge + q[0].airport_fees)

    def test_airindia_drops_business(self):
        q = select_quotes(module_for("airindia").parse(fixture("airindia")), CELL)
        self.assertEqual(len(q), 1)
        self.assertEqual(q[0].airline_iata, "AI")
        self.assertLess(q[0].all_in_cpi, 10000)

    def test_akasa(self):
        q = select_quotes(module_for("akasa").parse(fixture("akasa")), CELL)
        self.assertEqual(q[0].airline_iata, "QP")
        self.assertEqual(q[0].conv_fee, 0)

    def test_easemytrip_drops_student_top3(self):
        cell = Cell(origin="DEL", dest="BOM", source_class="OTA")
        q = select_quotes(module_for("easemytrip").parse(fixture("easemytrip")), cell)
        iatas = {x.airline_iata for x in q}
        self.assertEqual(iatas, {"6E", "AI", "QP"})
        self.assertTrue(all(x.conv_fee == 299 for x in q))
        self.assertTrue(all(x.all_in_consumer == round(x.all_in_cpi + x.conv_fee, 2) for x in q))

    def test_mmt_and_cleartrip_fee_split(self):
        cell = Cell(origin="DEL", dest="BOM", source_class="OTA")
        mmt = select_quotes(module_for("mmt").parse(fixture("makemytrip")), cell)
        ct = select_quotes(module_for("cleartrip").parse(fixture("cleartrip")), cell)
        self.assertGreaterEqual(len(mmt), 2)
        self.assertGreaterEqual(len(ct), 2)
        self.assertTrue(all(x.conv_fee == 349 for x in mmt))
        self.assertTrue(all(x.conv_fee == 249 for x in ct))

    def test_direct_filter(self):
        cell = Cell(origin="DEL", dest="BOM", source_class="OTA", require_direct=True)
        q = select_quotes(module_for("makemytrip").parse(fixture("makemytrip")), cell)
        self.assertTrue(all(x.is_direct for x in q))
        self.assertNotIn("SG", {x.airline_iata for x in q})

    def test_cli_fixture(self):
        cell = json.dumps({"origin": "DEL", "dest": "BOM", "cabin": "ECONOMY", "source_class": "AIRLINE_DIRECT"})
        proc = subprocess.run(
            [sys.executable, str(ROOT / "collect.py"), "--source", "indigo", "--cell", cell, "--departure", "2026-11-24", "--mode", "fixture"],
            cwd=ROOT,
            capture_output=True,
            text=True,
            check=True,
        )
        body = json.loads(proc.stdout)
        self.assertEqual(body["source"], "indigo")
        self.assertEqual(body["mode"], "fixture")
        self.assertEqual(len(body["quotes"]), 1)
        self.assertEqual(body["quotes"][0]["airline_iata"], "6E")
        self.assertIsNone(body["error"])

    def test_live_json_walker_ota(self):
        from iapi_adapters.live import offers_from_json
        offers = offers_from_json("easemytrip", {
            "lst": [
                {"AC": "6E", "FNM": "6E-201", "Fsc": 5320, "Stp": 0},
                {"AC": "AI", "FNM": "AI-441", "Fsc": 6100, "Stp": 0},
                {"AC": "QP", "FNM": "QP-1121", "Fsc": 5010, "Stp": 0},
            ]
        })
        iatas = {o.airline_iata for o in offers}
        self.assertEqual(iatas, {"6E", "AI", "QP"})

    def test_emt_airbus_parse_top3(self):
        from iapi_adapters.sources.easemytrip import parse_airbus
        cell = Cell(origin="DEL", dest="BOM", source_class="OTA")
        payload = {
            "CFee": 449,
            "dctFltDtl": {
                "1": {"AC": "6E", "FN": "201", "STP": "0"},
                "2": {"AC": "AI", "FN": "441", "STP": "0"},
                "3": {"AC": "QP", "FN": "1121", "STP": "0"},
            },
            "j": [{"s": [
                {"TF": 6200, "b": [{"FL": [1], "stp": 0}]},
                {"TF": 7100, "b": [{"FL": [2], "stp": 0}]},
                {"TF": 5900, "b": [{"FL": [3], "stp": 0}]},
            ]}],
        }
        q = select_quotes(parse_airbus(payload), cell)
        self.assertEqual([x.airline_iata for x in q], ["QP", "6E", "AI"])
        self.assertTrue(all(x.conv_fee == 449 for x in q))

    def test_source_class(self):
        self.assertEqual(source_class("indigo"), "AIRLINE_DIRECT")
        self.assertEqual(source_class("mmt"), "OTA")

    def test_quote_dict_coerces_numeric_flight_key(self):
        from iapi_adapters.money import offer
        from iapi_adapters.schema import quote_from_offer
        q = quote_from_offer(offer(airline="6E", flight=201, stops=0, total=5000, conv=0))
        d = q.to_dict()
        self.assertEqual(d["flight_key"], "201")
        self.assertIsInstance(d["all_in_cpi"], float)
        json.dumps(d, allow_nan=False)

    def test_keep_payload_caps_analytics(self):
        from iapi_adapters.live import keep_payload
        self.assertFalse(keep_payload("https://google-analytics.com/g/collect", b'{"a":1}'))
        self.assertFalse(keep_payload("https://example.com/x", b"not-json"))
        self.assertFalse(keep_payload("https://example.com/x", b"{" + b"x" * (300 * 1024)))
        airbus = b'{"j":[{"s":[{"TF":1}]}],"CFee":449}'
        self.assertTrue(keep_payload("https://flight.easemytrip.com/FlightList/AirBus_New", airbus))
        fat = airbus + b" " * (300 * 1024)
        self.assertTrue(
            keep_payload("https://flightservice-node.easemytrip.com/AirAvail_Lights/AirBus_New", fat)
        )

    def test_live_low_memory_falls_back(self):
        import os
        cell = json.dumps({"origin": "DEL", "dest": "BOM", "cabin": "ECONOMY", "require_direct": True})
        env = os.environ.copy()
        env["IAPI_LIVE_BROWSER"] = "0"
        proc = subprocess.run(
            [sys.executable, str(ROOT / "collect.py"), "--source", "easemytrip", "--cell", cell,
             "--departure", "2026-09-22", "--mode", "live", "--fallback-fixture"],
            cwd=ROOT, capture_output=True, text=True, env=env, check=False,
        )
        body = json.loads(proc.stdout)
        self.assertGreaterEqual(len(body["quotes"]), 1)
        self.assertEqual(body["mode"], "fixture")
        self.assertIn("LIVE_SKIPPED:LOW_MEMORY", body["warnings"])
        self.assertIn("FALLBACK_FIXTURE:LOW_MEMORY", body["warnings"])
        self.assertIsNone(body["error"])
        for q in body["quotes"]:
            self.assertIsInstance(q["flight_key"], (str, type(None)))
            self.assertIsInstance(q["all_in_cpi"], (int, float))

    def test_live_low_memory_without_fallback_is_blocked(self):
        import os
        cell = json.dumps({"origin": "DEL", "dest": "BOM", "cabin": "ECONOMY"})
        env = os.environ.copy()
        env["IAPI_LIVE_BROWSER"] = "0"
        proc = subprocess.run(
            [sys.executable, str(ROOT / "collect.py"), "--source", "easemytrip", "--cell", cell,
             "--departure", "2026-09-22", "--mode", "live"],
            cwd=ROOT, capture_output=True, text=True, env=env, check=False,
        )
        body = json.loads(proc.stdout)
        self.assertEqual(body["quotes"], [])
        self.assertEqual(body["error"], "SOURCE_BLOCKED")

    def test_skip_browser_env(self):
        import os
        from iapi_adapters.live import skip_browser
        old = os.environ.get("IAPI_LIVE_BROWSER")
        try:
            os.environ["IAPI_LIVE_BROWSER"] = "0"
            self.assertTrue(skip_browser())
            os.environ["IAPI_LIVE_BROWSER"] = "1"
            self.assertFalse(skip_browser())
            os.environ.pop("IAPI_LIVE_BROWSER", None)
            self.assertFalse(skip_browser())
        finally:
            if old is None:
                os.environ.pop("IAPI_LIVE_BROWSER", None)
            else:
                os.environ["IAPI_LIVE_BROWSER"] = old


if __name__ == "__main__":
    unittest.main()
