"use client";

import { useEffect, useMemo, useState } from "react";
import { IndexChart } from "@/components/IndexChart";
import { Banner, MethodFooter, PageTitle } from "@/components/Shell";
import { fetchIndices, type IndexPoint } from "@/lib/api";

const FROM = "2026-06-01";
const TO = "2026-11-15";

export default function SpreadPage() {
  const [air, setAir] = useState<IndexPoint[]>([]);
  const [ota, setOta] = useState<IndexPoint[]>([]);
  const [spread, setSpread] = useState<IndexPoint[]>([]);
  const [err, setErr] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    Promise.all([
      fetchIndices("AAPI-AIR", "DAILY", FROM, TO),
      fetchIndices("AAPI-OTA", "DAILY", FROM, TO),
      fetchIndices("AAPI-SPREAD", "DAILY", FROM, TO),
    ])
      .then(([a, o, s]) => {
        setAir(a.points ?? []);
        setOta(o.points ?? []);
        setSpread(s.points ?? []);
      })
      .catch((e: Error) => setErr(e.message))
      .finally(() => setLoading(false));
  }, []);

  const merged = useMemo(() => {
    const map = new Map<string, Record<string, string | number>>();
    for (const p of air) map.set(p.date, { date: p.date.slice(5), AIR: p.value });
    for (const p of ota) {
      const row = map.get(p.date) ?? { date: p.date.slice(5) };
      row.OTA = p.value;
      map.set(p.date, row);
    }
    for (const p of spread) {
      const row = map.get(p.date) ?? { date: p.date.slice(5) };
      row.SPREAD = p.value;
      map.set(p.date, row);
    }
    return [...map.values()];
  }, [air, ota, spread]);

  const lastS = spread[spread.length - 1];

  return (
    <>
      <PageTitle kicker="Officer" title="Airline-direct vs OTA" />
      {err ? <Banner kind="error">{err}</Banner> : null}
      {loading ? <Banner kind="info">Loading source-class series…</Banner> : null}
      <p className="mb-4 text-sm text-muted">
        Same locked spec on both source classes. AAPI-SPREAD = 100 × I<sub>OTA</sub> / I<sub>AIR</sub>.
        Convenience fees are not in the CPI price. Latest spread:{" "}
        {lastS ? lastS.value.toFixed(2) : "—"}.
      </p>
      <section className="card">
        <IndexChart
          data={merged}
          series={[
            { key: "AIR", name: "AAPI-AIR", color: "#0F2744" },
            { key: "OTA", name: "AAPI-OTA", color: "#0F766E" },
            { key: "SPREAD", name: "AAPI-SPREAD", color: "#C2410C" },
          ]}
        />
      </section>
      <MethodFooter />
    </>
  );
}
